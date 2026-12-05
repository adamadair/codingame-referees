// Package tronbattle is a Go port of the Tron Battle referee from
// eulerscheZahl's RefereeCollection (TronReferee.cs). CodinGame's own
// referee for this game was never published, so the C# one is the spec.
//
// Two to four light cycles move on a 30x20 grid, one cell per turn, and
// leave a wall behind them. A player who leaves the grid, hits a wall or
// sends an unknown direction is out, and its walls disappear. The last one
// left wins.
//
// The C# referee speaks its own "###" protocol. This port speaks the
// CodinGame runner protocol instead, like the other commands here, and
// gives players the same input and the same ranking for the same seed.
// What the runner protocol adds:
//
//   - The seed comes from the "seed" game parameter. Without it (or when
//     it is negative, which C# treats as "no seed"), a seed is drawn from
//     the clock instead of using an unseeded Random, so that the game can
//     be replayed from UINPUT.
//   - A timeout loses like an invalid move; the C# referee has no
//     timeouts.
//   - SCORES ranks the players: the winner gets playerCount-1, the next
//     one playerCount-2, and so on, following "###End".
package tronbattle

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"regexp"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"github.com/adamadair/codingame-referees/internal/dotnet"
	"github.com/adamadair/codingame-referees/internal/jprops"
)

// Referee plays one game. The zero value is ready to use.
type Referee struct {
	// Clock returns the time in milliseconds, which picks the seed when the
	// runner sends none. Nil means the current time.
	Clock func() int64

	board   *Board
	seed    int32
	current *Player
	out     *bufio.Writer
	done    bool
}

// PanicError reports a panic inside the referee, where C# would have
// crashed with an unhandled exception.
type PanicError struct {
	Value any
	Stack []byte
}

func (e *PanicError) Error() string { return fmt.Sprintf("panic: %v\n%s", e.Value, e.Stack) }

// Run plays one game with a default Referee.
func Run(in io.Reader, out io.Writer) error {
	return (&Referee{}).Run(in, out)
}

var headerPattern = regexp.MustCompile(`^\[\[([A-Z_]+)\] ?([0-9]+)\]$`)

// Run reads the runner's commands from in and writes the referee's answers
// to out. It returns nil once the scores are printed, and an error when the
// referee stops without them: malformed or truncated input, a bad seed, or
// a crash the C# referee also has (an empty output line).
func (r *Referee) Run(in io.Reader, out io.Writer) (err error) {
	defer func() {
		if p := recover(); p != nil {
			err = &PanicError{Value: p, Stack: debug.Stack()}
		}
	}()
	r.out = bufio.NewWriter(out)
	lr := &lineReader{r: bufio.NewReader(in)}
	for !r.done {
		line, err := lr.next()
		if err != nil {
			return err
		}
		m := headerPattern.FindStringSubmatch(line)
		if m == nil {
			return fmt.Errorf("malformed command %q", line)
		}
		n, err := strconv.Atoi(m[2])
		if err != nil {
			return fmt.Errorf("malformed command %q", line)
		}
		lines := make([]string, n)
		for i := range lines {
			if lines[i], err = lr.next(); err != nil {
				return err
			}
		}
		switch m[1] {
		case "INIT":
			err = r.initGame(lines)
		case "GET_GAME_INFO":
			r.getGameInfo()
		case "SET_PLAYER_OUTPUT":
			err = r.setPlayerOutput(lines)
		case "SET_PLAYER_TIMEOUT":
			err = r.setPlayerTimeout()
		default:
			err = fmt.Errorf("unknown command %q", m[1])
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// lineReader splits the input on '\n', dropping a '\r' before it.
type lineReader struct{ r *bufio.Reader }

func (l *lineReader) next() (string, error) {
	s, err := l.r.ReadString('\n')
	if err != nil && (err != io.EOF || s == "") {
		if err == io.EOF {
			return "", errors.New("input ended before the game was over")
		}
		return "", err
	}
	s = strings.TrimSuffix(s, "\n")
	return strings.TrimSuffix(s, "\r"), nil
}

func (r *Referee) clock() int64 {
	if r.Clock != nil {
		return r.Clock()
	}
	return time.Now().UnixMilli()
}

// initGame is "###Seed" and "###Start": the player count, then the game
// parameters as properties lines.
func (r *Referee) initGame(lines []string) error {
	if r.board != nil {
		return errors.New("INIT sent twice")
	}
	if len(lines) == 0 {
		return errors.New("INIT without a player count")
	}
	playerCount, err := dotnet.ParseInt(lines[0])
	if err != nil {
		return fmt.Errorf("player count %q: %w", lines[0], err)
	}
	props := jprops.New()
	for _, l := range lines[1:] {
		if err := props.Load(l); err != nil {
			return err
		}
	}
	seed := int32(-1)
	if s, ok := props.Get("seed"); ok {
		// int.Parse(lineParts[1]): a bad seed crashes the C# referee.
		if seed, err = dotnet.ParseInt(s); err != nil {
			return fmt.Errorf("seed %q: %w", s, err)
		}
	}
	if seed < 0 {
		seed = int32(r.clock() & 0x7fffffff)
	}
	r.seed = seed
	r.board = NewBoard(int(playerCount), seed)
	return nil
}

// getGameInfo asks the next player of the round to move, starting a new
// round (Main's "while (board.Play()) board.Tick()") when the last one is
// over, or prints the result when the game is.
func (r *Referee) getGameInfo() {
	b := r.board
	if b == nil {
		panic("GET_GAME_INFO before INIT")
	}
	if len(b.turnOrder) == 0 {
		if r.current != nil {
			b.endRound()
		}
		if !b.Play() {
			r.declareWinner()
			return
		}
		b.startRound()
	}
	r.current = b.turnOrder[0]
	b.turnOrder = b.turnOrder[1:]
	timeout := "100"
	if b.round == 0 {
		timeout = "1000"
	}
	r.dump("NEXT_PLAYER_INPUT", b.input(r.current)...)
	r.dump("NEXT_PLAYER_INFO", strconv.Itoa(r.current.ID), "1", timeout)
}

// setPlayerOutput reads the player's line like Tick: the first word,
// splitting on spaces only.
func (r *Referee) setPlayerOutput(lines []string) error {
	if r.current == nil {
		return errors.New("SET_PLAYER_OUTPUT before GET_GAME_INFO")
	}
	if len(lines) == 0 {
		return errors.New("SET_PLAYER_OUTPUT without a line")
	}
	var words []string
	for _, w := range strings.Split(lines[0], " ") {
		if w != "" {
			words = append(words, w)
		}
	}
	if len(words) == 0 {
		// Split(...)[0] on a blank line.
		panic("System.IndexOutOfRangeException: Index was outside the bounds of the array.")
	}
	r.board.move(r.current, words[0], true)
	return nil
}

func (r *Referee) setPlayerTimeout() error {
	if r.current == nil {
		return errors.New("SET_PLAYER_TIMEOUT before GET_GAME_INFO")
	}
	r.board.move(r.current, "", false)
	return nil
}

// declareWinner prints the seed that replays the game and the ranking as
// scores.
func (r *Referee) declareWinner() {
	ranking := r.board.DeclareWinner()
	scores := make([]string, len(ranking)) // empty for a negative count, like C#
	for rank, id := range ranking {
		scores[id] = fmt.Sprintf("%d %d", id, len(ranking)-1-rank)
	}
	r.dump("UINPUT", "seed="+strconv.Itoa(int(r.seed)))
	r.dump("SCORES", scores...)
	r.done = true
}

func (r *Referee) dump(id string, lines ...string) {
	r.out.WriteString("[[" + id + "] " + strconv.Itoa(len(lines)) + "]\n")
	for _, l := range lines {
		r.out.WriteString(l + "\n")
	}
	r.out.Flush()
}
