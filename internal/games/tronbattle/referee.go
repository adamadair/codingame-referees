// Package tronbattle is a Go port of the Tron Battle referee from
// eulerscheZahl's RefereeCollection (TronReferee.cs). CodinGame's own
// referee for this game was never published, so the C# one is the spec.
//
// Two to four light cycles move on a 30x20 grid, one cell per turn, and
// leave a wall behind them. A player who leaves the grid, hits a wall or
// sends an unknown direction is out, and its walls disappear. The last one
// left wins.
//
// Like the C# referee, it speaks the "old referee" protocol that
// cg-brutaltester -o and cgarena -o use:
//
//	referee <- "###Seed <seed>" (optional), "###Start <players>"
//	referee -> "###Input <player>", the player's input lines,
//	           "###Output <player> 1"
//	referee <- the player's line
//	referee -> "###End <ranking, winner first>"
//
// Given the same input lines it prints the same output lines.
package tronbattle

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"runtime/debug"
	"time"

	"github.com/adamadair/codingame-referees/internal/dotnet"
)

// Referee is TronReferee.Main. The zero value is ready to use.
type Referee struct {
	// Clock returns the time in milliseconds. It seeds the static Random
	// that games without a seed use, where C# uses new Random(). Nil means
	// the current time.
	Clock func() int64

	// random is the static Board.random. It survives from game to game,
	// and "###Start" replaces it when the last "###Seed" was >= 0.
	random *dotnet.Random
	// boards holds the finished games, for tests.
	boards []*Board
}

// PanicError reports a panic inside the referee, where C# would have
// crashed with an unhandled exception.
type PanicError struct {
	Value any
	Stack []byte
}

func (e *PanicError) Error() string { return fmt.Sprintf("panic: %v\n%s", e.Value, e.Stack) }

// errEndOfInput is a player's line missing: C# crashes on null.Split.
var errEndOfInput = errors.New("System.NullReferenceException: input ended during a game")

// Run plays games with a default Referee.
func Run(in io.Reader, out io.Writer) error {
	return (&Referee{}).Run(in, out)
}

// console is the referee's Console: line input as Console.ReadLine reads it,
// and output flushed after every line, as cgarena needs.
type console struct {
	in  *dotnet.LineReader
	out *bufio.Writer
}

func (c *console) WriteLine(s string) {
	c.out.WriteString(s)
	c.out.WriteByte('\n')
	c.out.Flush()
}

func (c *console) ReadLine() (string, error) {
	line, ok, err := c.in.ReadLine()
	if err != nil {
		return "", err
	}
	if !ok {
		return "", errEndOfInput
	}
	return line, nil
}

// Run reads commands from in and plays a game for each "###Start", until
// the input ends. Lines other than "###Seed" and "###Start" are ignored.
//
// It returns nil when the input ends between games; C# crashes there with
// a NullReferenceException, after the game is over. It returns an error
// where C# crashes during a game: a bad number after "###Seed" or
// "###Start", or a player line that is missing or blank.
func (r *Referee) Run(in io.Reader, out io.Writer) (err error) {
	defer func() {
		if p := recover(); p != nil {
			err = &PanicError{Value: p, Stack: debug.Stack()}
		}
	}()
	con := &console{in: dotnet.NewLineReader(in), out: bufio.NewWriter(out)}
	seed := int32(-1)
	for {
		line, ok, err := con.in.ReadLine()
		if err != nil {
			return err
		}
		if !ok {
			return nil
		}
		lineParts := dotnet.Split(line)
		switch lineParts[0] {
		case "###Seed":
			if seed, err = parseArg(lineParts); err != nil {
				return err
			}
		case "###Start":
			playerCount, err := parseArg(lineParts)
			if err != nil {
				return err
			}
			if seed >= 0 {
				r.random = dotnet.NewRandom(seed)
			} else if r.random == nil {
				r.random = dotnet.NewRandom(int32(r.clock() & 0x7fffffff))
			}
			board := NewBoard(int(playerCount), r.random)
			for board.Play() {
				if err := board.Tick(con); err != nil {
					return err
				}
			}
			board.DeclareWinner(con)
			r.boards = append(r.boards, board)
		}
	}
}

// parseArg is int.Parse(lineParts[1]).
func parseArg(lineParts []string) (int32, error) {
	if len(lineParts) < 2 {
		return 0, errors.New("System.IndexOutOfRangeException: Index was outside the bounds of the array.")
	}
	v, err := dotnet.ParseInt(lineParts[1])
	if err != nil {
		return 0, fmt.Errorf("%s %q: %w", lineParts[0], lineParts[1], err)
	}
	return v, nil
}

func (r *Referee) clock() int64 {
	if r.Clock != nil {
		return r.Clock()
	}
	return time.Now().UnixMilli()
}
