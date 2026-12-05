// Package arena plays one game the way CodinGame's SDK command line
// (CommandLineInterface) does, which is what cgarena expects from a
// referee: it starts the bots, drives a referee that speaks the runner
// protocol, prints each player's score on its own line in seat order, then
// the UINPUT lines (the game parameters, such as "seed=42"), and can write
// a JSON log of the game.
package arena

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Referee is a referee that speaks the runner protocol on in and out, such
// as cgref.Run or a game's own Run function.
type Referee func(in io.Reader, out io.Writer) error

// Agent is one player.
type Agent interface {
	// Send gives the player its input lines. It never blocks.
	Send(lines []string)
	// Receive waits up to timeout for n lines from the player. ok is false
	// when they don't all come in time or the player has stopped.
	Receive(n int, timeout time.Duration) (lines []string, ok bool)
	// Stop ends the player.
	Stop()
}

// Tooltip is one viewer tooltip, as the referee's TOOLTIP blocks give it.
type Tooltip struct {
	Text   string `json:"text"`
	Player int    `json:"player"`
	Turn   int    `json:"turn"`
}

// Result is how a game ended.
type Result struct {
	// Scores holds one score per player, in seat order.
	Scores []int
	// UInput holds the parameters that replay the game, "key=value" each.
	UInput []string
	// Tooltips and Summaries are the viewer's tooltips and per-turn
	// summaries, for the JSON log.
	Tooltips  []Tooltip
	Summaries []string
	// Timeouts counts, per player, the turns it lost by timing out or
	// stopping.
	Timeouts []int
}

var headerPattern = regexp.MustCompile(`^\[\[([A-Z_]+)\] ([0-9]+)\]$`)

// Play plays one game between agents (in seat order) on a referee, sending
// params as the [[INIT]] lines after the player count. It returns an error
// when the referee stops without printing scores. The agents are not
// stopped.
func Play(ref Referee, agents []Agent, params []string) (*Result, error) {
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	refErr := make(chan error, 1)
	go func() {
		err := func() (err error) {
			defer func() {
				if p := recover(); p != nil {
					err = fmt.Errorf("referee panicked: %v", p)
				}
			}()
			return ref(inR, outW)
		}()
		inR.CloseWithError(io.ErrClosedPipe) // unblock our writes
		outW.Close()
		refErr <- err
	}()

	res, err := drive(inW, outR, agents, params)
	inW.Close()
	go io.Copy(io.Discard, outR) // let the referee finish writing
	if rerr := <-refErr; rerr != nil {
		return nil, rerr
	}
	if err != nil {
		return nil, err
	}
	return res, nil
}

func drive(in io.Writer, out io.Reader, agents []Agent, params []string) (*Result, error) {
	res := &Result{Timeouts: make([]int, len(agents))}
	// The referee's output is read by its own goroutine: the pipes have no
	// buffer, and the referee may print while we are sending it a command.
	lines := make(chan string, 256)
	go func() {
		defer close(lines)
		sc := bufio.NewScanner(out)
		sc.Buffer(make([]byte, 1<<20), 1<<26)
		for sc.Scan() {
			lines <- sc.Text()
		}
	}()
	defer func() {
		go func() {
			for range lines {
			}
		}()
	}()
	send := func(lines ...string) {
		_, _ = io.WriteString(in, strings.Join(lines, "\n")+"\n")
	}
	readBlock := func() (string, []string, error) {
		head, ok := <-lines
		if !ok {
			return "", nil, errors.New("referee output ended before the scores")
		}
		m := headerPattern.FindStringSubmatch(head)
		if m == nil {
			return "", nil, fmt.Errorf("unexpected referee output %q", head)
		}
		n, _ := strconv.Atoi(m[2])
		block := make([]string, 0, n)
		for len(block) < n {
			l, ok := <-lines
			if !ok {
				return "", nil, fmt.Errorf("referee output ended inside a %s block", m[1])
			}
			block = append(block, l)
		}
		return m[1], block, nil
	}

	send(append([]string{fmt.Sprintf("[[INIT] %d]", len(params)+1), strconv.Itoa(len(agents))}, params...)...)
	for turn := 0; ; turn++ {
		send("[[GET_GAME_INFO] 0]")
		var input, info []string
		haveInput := false
		for !haveInput || info == nil {
			cmd, lines, err := readBlock()
			if err != nil {
				return nil, err
			}
			switch cmd {
			case "NEXT_PLAYER_INPUT":
				input, haveInput = lines, true
			case "NEXT_PLAYER_INFO":
				if len(lines) < 3 {
					return nil, fmt.Errorf("short NEXT_PLAYER_INFO %q", lines)
				}
				info = lines
			case "SUMMARY":
				res.Summaries = append(res.Summaries, strings.Join(lines, "\n"))
			case "TOOLTIP":
				for i := 0; i+1 < len(lines); i += 2 {
					p, _ := strconv.Atoi(lines[i+1])
					res.Tooltips = append(res.Tooltips, Tooltip{Text: lines[i], Player: p, Turn: turn})
				}
			case "UINPUT":
				res.UInput = lines
			case "SCORES":
				res.Scores = make([]int, len(agents))
				for _, l := range lines {
					var p, score int
					if _, err := fmt.Sscanf(l, "%d %d", &p, &score); err != nil || p < 0 || p >= len(agents) {
						return nil, fmt.Errorf("bad score line %q", l)
					}
					res.Scores[p] = score
				}
				return res, nil
			}
		}

		p, err1 := strconv.Atoi(info[0])
		expected, err2 := strconv.Atoi(info[1])
		ms, err3 := strconv.Atoi(info[2])
		if err := errors.Join(err1, err2, err3); err != nil || p < 0 || p >= len(agents) {
			return nil, fmt.Errorf("bad NEXT_PLAYER_INFO %q", info)
		}
		agents[p].Send(input)
		lines, ok := agents[p].Receive(expected, time.Duration(ms)*time.Millisecond)
		if !ok {
			res.Timeouts[p]++
			agents[p].Stop() // the referee won't ask it again
			send("[[SET_PLAYER_TIMEOUT] 0]")
			continue
		}
		send(append([]string{fmt.Sprintf("[[SET_PLAYER_OUTPUT] %d]", len(lines))}, lines...)...)
	}
}

// Config is one game to play with Main.
type Config struct {
	// Players holds each player's command line, in seat order. It is split
	// on white space and run without a shell.
	Players []string
	// Params are the [[INIT]] parameter lines, such as "seed=42".
	Params []string
	// LogFile, if not empty, receives the game's JSON log.
	LogFile string
}

// Main plays one game with process players and prints the result like the
// SDK command line: one score per line in seat order, then the UINPUT
// lines. Player stderr goes to stderr, each line prefixed with
// "Player <n>: " (counting from 1).
func Main(ref Referee, cfg Config, stdout, stderr io.Writer) error {
	errW := &lockedWriter{w: stderr}
	agents := make([]Agent, len(cfg.Players))
	for i, c := range cfg.Players {
		agents[i] = StartProcess(c, &prefixWriter{w: errW, prefix: "Player " + strconv.Itoa(i+1) + ": "})
	}
	defer func() {
		for _, a := range agents {
			a.Stop()
		}
	}()

	res, err := Play(ref, agents, cfg.Params)
	if err != nil {
		return err
	}
	var b strings.Builder
	for _, s := range res.Scores {
		b.WriteString(strconv.Itoa(s) + "\n")
	}
	for _, l := range res.UInput {
		b.WriteString(l + "\n")
	}
	if _, err := io.WriteString(stdout, b.String()); err != nil {
		return err
	}
	if cfg.LogFile != "" {
		return WriteLog(cfg.LogFile, res)
	}
	return nil
}

// WriteLog writes the game's JSON log in the shape of the CodinGame SDK's
// game result, with the keys cgarena reads: "scores" (keyed by seat),
// "tooltips" and "summaries", plus "uinput".
func WriteLog(path string, res *Result) error {
	scores := map[string]int{}
	for i, s := range res.Scores {
		scores[strconv.Itoa(i)] = s
	}
	log := struct {
		Scores    map[string]int `json:"scores"`
		UInput    []string       `json:"uinput"`
		Tooltips  []Tooltip      `json:"tooltips"`
		Summaries []string       `json:"summaries"`
	}{scores, nonNil(res.UInput), res.Tooltips, nonNil(res.Summaries)}
	if log.Tooltips == nil {
		log.Tooltips = []Tooltip{}
	}
	data, err := json.MarshalIndent(log, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

type lockedWriter struct {
	mu sync.Mutex
	w  io.Writer
}

func (l *lockedWriter) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.w.Write(p)
}

// prefixWriter writes each line with a prefix.
type prefixWriter struct {
	w      io.Writer
	prefix string
	mu     sync.Mutex
	buf    []byte
}

func (p *prefixWriter) Write(b []byte) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.buf = append(p.buf, b...)
	for {
		i := strings.IndexByte(string(p.buf), '\n')
		if i < 0 {
			return len(b), nil
		}
		if _, err := p.w.Write(append([]byte(p.prefix), p.buf[:i+1]...)); err != nil {
			return len(b), err
		}
		p.buf = p.buf[i+1:]
	}
}

// Flush writes a final line without a newline.
func (p *prefixWriter) Flush() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.buf) > 0 {
		p.w.Write(append(append([]byte(p.prefix), p.buf...), '\n'))
		p.buf = nil
	}
}
