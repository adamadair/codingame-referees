// Package cli holds what every referee command shares: the -l and -h
// flags, running one game on stdin and stdout, logging errors and exit
// codes.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"time"

	"github.com/adamadair/codingame-referees/internal/arena"
	"github.com/adamadair/codingame-referees/internal/jstrings"
)

// Play runs one game, reading the runner's commands from in and writing
// the referee's answers to out. It returns an error when the referee stops
// without printing scores.
type Play func(in io.Reader, out io.Writer) error

const commonUsage = `
Exit status
  0 when the game ends normally, 1 if the input is malformed, ends before
  the game is over, or the referee fails, 2 for bad command-line arguments.

Options
`

// Arena enables the cgarena mode of a runner-protocol referee: with -p1
// and -p2, the command starts the bots and plays one game itself, like
// CodinGame's SDK command line (see package arena).
type Arena struct {
	// SeedParams turns -seed into the [[INIT]] parameter lines. Nil means
	// "seed=<seed>".
	SeedParams func(seed int64, players int) []string
}

// Main runs a referee command and exits. usage is the command's own help
// text; the exit status and options sections are appended to it.
func Main(name, usage string, play Play) {
	os.Exit(Run(name, usage, play, os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// MainArena is Main for a referee that also has the cgarena mode.
func MainArena(name, usage string, play Play, a Arena) {
	os.Exit(RunArena(name, usage, play, a, os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// Run is Main without the exit, for tests. It returns the exit status.
func Run(name, usage string, play Play, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	return run(name, usage, play, nil, args, stdin, stdout, stderr)
}

// RunArena is MainArena without the exit, for tests.
func RunArena(name, usage string, play Play, a Arena, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	return run(name, usage, play, &a, args, stdin, stdout, stderr)
}

func run(name, usage string, play Play, a *Arena, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet(name, flag.ContinueOnError)
	flags.SetOutput(stderr)
	logHelp := "append errors to `logfile` as well as stderr (by default no log file is written)"
	var players [4]*string
	var seed *string
	if a != nil {
		logHelp = "without -p1: append errors to `logfile` as well as stderr; with -p1: write the game's JSON log to logfile (by default no log file is written)"
		for i := range players {
			players[i] = flags.String("p"+strconv.Itoa(i+1), "", fmt.Sprintf("player %d's command line: play one game with the bots, as cgarena does (`command`)", i+1))
		}
		seed = flags.String("seed", "", "with -p1: the game's random `seed` (by default the referee picks one)")
	}
	logFile := flags.String("l", "", logHelp)
	flags.Usage = func() {
		fmt.Fprint(flags.Output(), usage, commonUsage)
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() > 0 {
		fmt.Fprintf(stderr, "%s: unexpected argument %q\n", name, flags.Arg(0))
		flags.Usage()
		return 2
	}

	if a != nil {
		var commands []string
		for _, p := range players {
			if *p != "" {
				commands = append(commands, *p)
			}
		}
		if len(commands) > 0 || *seed != "" {
			return runArena(name, play, a, commands, *seed, *logFile, stderr, stdout)
		}
	}

	err := play(stdin, stdout)
	if err == nil {
		return 0
	}
	fmt.Fprintf(stderr, "%s: %v\n", name, err)
	if *logFile != "" {
		if logErr := appendLog(*logFile, name, err); logErr != nil {
			fmt.Fprintf(stderr, "%s: cannot write log: %v\n", name, logErr)
		}
	}
	return 1
}

// runArena plays one game with bot processes. Like the SDK command line,
// it needs players 1 and 2; players 3 and 4 are optional, and the players
// given are seated in order.
func runArena(name string, play Play, a *Arena, commands []string, seed, logFile string, stderr, stdout io.Writer) int {
	if len(commands) < 2 {
		fmt.Fprintf(stderr, "%s: -p1 and -p2 are both needed to play a game\n", name)
		return 2
	}
	var params []string
	if seed != "" {
		s, err := jstrings.ParseLong(seed)
		if err != nil {
			fmt.Fprintf(stderr, "%s: bad -seed %q\n", name, seed)
			return 2
		}
		if a.SeedParams != nil {
			params = a.SeedParams(s, len(commands))
		} else {
			params = []string{"seed=" + strconv.FormatInt(s, 10)}
		}
	}
	cfg := arena.Config{Players: commands, Params: params, LogFile: logFile}
	if err := arena.Main(arena.Referee(play), cfg, stdout, stderr); err != nil {
		fmt.Fprintf(stderr, "%s: %v\n", name, err)
		return 1
	}
	return 0
}

// appendLog adds a timestamped error report to the log file.
func appendLog(path, name string, err error) error {
	f, openErr := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if openErr != nil {
		return openErr
	}
	_, writeErr := fmt.Fprintf(f, "%s %s: %v\n", time.Now().Format(time.RFC3339), name, err)
	return errors.Join(writeErr, f.Close())
}
