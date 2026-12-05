package harness

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// RefereeCollectionEnv names the environment variable that points at
// eulerscheZahl's RefereeCollection (C# referees, one folder per game).
const RefereeCollectionEnv = "CG_REFEREE_COLLECTION"

// RefereeCollectionDir returns $CG_REFEREE_COLLECTION, or ../RefereeCollection
// next to this module. ok is false if neither exists.
func RefereeCollectionDir() (dir string, ok bool) {
	if d := os.Getenv(RefereeCollectionEnv); d != "" {
		return d, isDir(d)
	}
	root, err := moduleRoot()
	if err != nil {
		return "", false
	}
	d := filepath.Join(filepath.Dir(root), "RefereeCollection")
	return d, isDir(d)
}

// MonoAvailable reports whether mono and mcs are on the PATH.
func MonoAvailable() bool {
	_, err1 := exec.LookPath("mono")
	_, err2 := exec.LookPath("mcs")
	return err1 == nil && err2 == nil
}

// CompileCSharp compiles C# sources into the executable out with mcs,
// referencing the given assemblies (such as "System.Drawing").
func CompileCSharp(ctx context.Context, out string, refs []string, sources ...string) error {
	args := []string{"-nowarn:all", "-out:" + out}
	for _, r := range refs {
		args = append(args, "-r:"+r)
	}
	args = append(args, sources...)
	b, err := exec.CommandContext(ctx, "mcs", args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("mcs: %w\n%s", err, b)
	}
	return nil
}

// MonoCommand returns a command that runs a compiled C# referee. It sets
// LANG=en_US.UTF-8: mono picks the console encoding and the culture (used
// by ToUpper and int.Parse) from it.
func MonoCommand(ctx context.Context, exe string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "mono", exe)
	cmd.Env = append(os.Environ(), "LANG=en_US.UTF-8", "LC_ALL=en_US.UTF-8")
	return cmd
}

// RunCollectionCommand plays a game against a referee that speaks the
// "old referee" protocol of the RefereeCollection (cg-brutaltester -o,
// cgarena -o) instead of the runner's:
//
//	referee <- "###Seed <seed>" (only when cfg.Params has seed=<seed>)
//	referee <- "###Start <players>"
//	referee -> "###Input <player>", the player's input lines,
//	           "###Output <player> <lines>"
//	referee <- the player's lines
//	referee -> "###End <ranking, winner first>"
//
// The transcript uses the runner protocol's event kinds: INPUT, OUTPUT and
// SCORES. The protocol has no timeouts, so a bot must not return nil. The
// ranking becomes SCORES lines "<player> <score>" in player order, where
// the winner scores players-1, the next one players-2, and so on. Blocks
// holds no blocks; Stderr has the referee's error stream.
func RunCollectionCommand(ctx context.Context, cmd *exec.Cmd, cfg Config) (*Transcript, error) {
	ctx, cancel := context.WithTimeout(ctx, cfg.timeout())
	defer cancel()
	t := &Transcript{}
	if len(cfg.Bots) != cfg.PlayerCount {
		return t, fmt.Errorf("harness: %d bots for %d players", len(cfg.Bots), cfg.PlayerCount)
	}
	start, err := collectionStart(cfg)
	if err != nil {
		return t, err
	}

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return t, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return t, err
	}
	var stderr strings.Builder
	cmd.Stderr = &lockedWriter{w: &stderr}
	if err := cmd.Start(); err != nil {
		return t, err
	}

	lines := make(chan string, 64)
	go func() {
		defer close(lines)
		sc := bufio.NewScanner(stdout)
		sc.Buffer(make([]byte, 1<<20), 1<<26)
		for sc.Scan() {
			lines <- sc.Text()
		}
	}()
	runErr := driveCollection(ctx, stdin, lines, cfg, start, t)
	stdin.Close()

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		_ = cmd.Process.Kill()
		<-done
	}
	go func() {
		for range lines {
		}
	}()
	t.Stderr = stderr.String()
	return t, runErr
}

// RunCollectionFunc is RunCollectionCommand for an in-process referee, such
// as a Go port. Whatever referee returns or prints on errOut is in Stderr.
func RunCollectionFunc(ctx context.Context, referee func(in io.Reader, out, errOut io.Writer), cfg Config) (*Transcript, error) {
	ctx, cancel := context.WithTimeout(ctx, cfg.timeout())
	defer cancel()
	t := &Transcript{}
	if len(cfg.Bots) != cfg.PlayerCount {
		return t, fmt.Errorf("harness: %d bots for %d players", len(cfg.Bots), cfg.PlayerCount)
	}
	start, err := collectionStart(cfg)
	if err != nil {
		return t, err
	}

	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	var stderr strings.Builder
	errW := &lockedWriter{w: &stderr}
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		defer outW.Close()
		defer inR.CloseWithError(io.ErrClosedPipe)
		defer func() {
			if p := recover(); p != nil {
				fmt.Fprintf(errW, "referee panicked: %v\n", p)
			}
		}()
		referee(inR, outW, errW)
	}()
	lines := make(chan string, 64)
	go func() {
		defer close(lines)
		sc := bufio.NewScanner(outR)
		sc.Buffer(make([]byte, 1<<20), 1<<26)
		for sc.Scan() {
			lines <- sc.Text()
		}
	}()

	runErr := driveCollection(ctx, inW, lines, cfg, start, t)
	inW.Close() // like cgarena, close the referee's input after ###End
	go func() {
		for range lines {
		}
	}()
	select {
	case <-finished:
	case <-time.After(5 * time.Second):
		outR.CloseWithError(io.ErrClosedPipe)
		<-finished
	}
	t.Stderr = stderr.String()
	return t, runErr
}

// collectionStart turns the seed parameter, the only one, into "###Seed".
func collectionStart(cfg Config) ([]string, error) {
	var start []string
	for _, p := range cfg.Params {
		k, v, ok := strings.Cut(p, "=")
		if !ok || strings.TrimSpace(k) != "seed" {
			return nil, fmt.Errorf("harness: unsupported parameter %q", p)
		}
		start = append(start, "###Seed "+v)
	}
	return append(start, "###Start "+strconv.Itoa(cfg.PlayerCount)), nil
}

func driveCollection(ctx context.Context, in io.Writer, out <-chan string, cfg Config,
	start []string, t *Transcript) error {
	send := func(lines ...string) {
		_, _ = io.WriteString(in, strings.Join(lines, "\n")+"\n")
	}
	recv := func() (string, error) {
		select {
		case l, ok := <-out:
			if !ok {
				return "", errors.New("referee output ended before ###End")
			}
			return l, nil
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
	maxTurns := cfg.MaxTurns
	if maxTurns == 0 {
		maxTurns = 10000
	}

	send(start...)
	for turn := 0; ; turn++ {
		if turn >= maxTurns {
			return fmt.Errorf("harness: no ###End after %d turns", maxTurns)
		}
		head, err := recv()
		if err != nil {
			return err
		}
		f := strings.Fields(head)
		switch {
		case len(f) > 0 && f[0] == "###End":
			scores := make([]string, len(f)-1)
			for rank, s := range f[1:] {
				id, err := strconv.Atoi(s)
				if err != nil || id < 0 || id >= len(scores) {
					return fmt.Errorf("bad ranking %q", head)
				}
				scores[id] = fmt.Sprintf("%d %d", id, len(scores)-1-rank)
			}
			t.Events = append(t.Events, Event{Kind: "SCORES", Player: -1, Lines: scores})
			t.Finished = true
			return nil
		case len(f) == 2 && f[0] == "###Input":
			p, err := strconv.Atoi(f[1])
			if err != nil || p < 0 || p >= len(cfg.Bots) {
				return fmt.Errorf("bad input header %q", head)
			}
			var input []string
			var expected int
			for {
				l, err := recv()
				if err != nil {
					return err
				}
				if of := strings.Fields(l); len(of) == 3 && of[0] == "###Output" {
					if of[1] != f[1] {
						return fmt.Errorf("output header %q after %q", l, head)
					}
					if expected, err = strconv.Atoi(of[2]); err != nil {
						return fmt.Errorf("bad output header %q", l)
					}
					break
				}
				input = append(input, l)
			}
			t.Events = append(t.Events, Event{Kind: "INPUT", Player: p, Lines: input})
			output := cfg.Bots[p].Play(input, expected)
			if output == nil {
				return errors.New("harness: the ### protocol has no timeouts")
			}
			t.Events = append(t.Events, Event{Kind: "OUTPUT", Player: p, Lines: output})
			send(output...)
		default:
			return fmt.Errorf("unexpected referee output %q", head)
		}
	}
}
