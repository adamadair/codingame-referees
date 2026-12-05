// Command cg-tron-battle is a referee for the CodinGame game Tron Battle,
// ported from the C# referee in eulerscheZahl's RefereeCollection. Run it
// with -h for usage.
package main

import (
	"github.com/adamadair/codingame-referees/internal/cli"
	"github.com/adamadair/codingame-referees/internal/games/tronbattle"
)

const usage = `cg-tron-battle: referee for the CodinGame game "Tron Battle"

Usage:
  cg-tron-battle [-l logfile]

Playing games with cgarena
  cg-tron-battle is an "old" referee, so run cgarena with -o. cgarena then
  starts the bots itself, sends each game's seed and plays the games:

    cgarena -o -r cg-tron-battle -p1 "python3 bot1.py" -p2 ./bot2 -n 100 -t 4 -s

  -p3 and -p4 add players for 3- and 4-player games. Each game runs in its
  own referee process with seed i+game (see cgarena's -i), so a game can be
  replayed with the same -i. With -l <dir>, cgarena saves every line it
  passed between the referee and the bots in <dir>/match_<game>.log.

  The referee has no time limit for a move: a bot that hangs stops the game
  only when cgarena's -timeout kills it, and the game is then invalid. A bot
  that exits early loses (cgarena counts it as a crash).

  cg-brutaltester's -o mode drives it the same way:

    java -jar cg-brutaltester.jar -o -r "cg-tron-battle" -p1 ./bot1 -p2 ./bot2

Protocol
  It speaks the RefereeCollection's line protocol on stdin and stdout:

    in:  ###Seed <seed>        optional; a negative seed means "no seed"
    in:  ###Start <players>    plays one game
    out: ###Input <player>     followed by that player's input lines
    out: ###Output <player> 1  the runner answers with the player's line
    out: ###End <ranking>      player numbers, winner first

  Other lines are ignored. Several games can be played in one process: the
  seed stays until the next ###Seed, and games without one continue the
  previous game's random numbers (the first draws from the clock).

The game
  CodinGame never published its referee for this game. This is a Go port of
  the C# referee from eulerscheZahl's RefereeCollection (TronReferee.cs):
  given the same input lines, it prints the same output lines. That referee
  differs from CodinGame's game in places, and the port keeps its
  behaviour:

  - In each player line "X0 Y0 X1 Y1", X0 Y0 is the cycle's previous
    position, not its starting position.
  - Only the first word of a player's line counts, split on spaces. It is
    compared to UP, DOWN, LEFT and RIGHT after converting it to upper case
    (en-US rules, so "rıght" with a dotless i is RIGHT). Anything else
    loses, and the player's walls disappear.
  - A blank player line, or a missing or bad number after ###Seed or
    ###Start, crashes the C# referee, so this one exits with an error too.
  - The game ends only between rounds: when a round leaves one cycle, the
    players after the last crash still move in it, and the last one to
    crash ranks first.
  - There is no round limit; the grid fills up after 600 moves at most.
  - 2 to 4 players, like CodinGame, but other counts run too: with 0 or 1
    player the game ends at once.

  The C# referee also writes PNG frames when given a folder; this port
  doesn't.
`

func main() {
	cli.Main("cg-tron-battle", usage, tronbattle.Run)
}
