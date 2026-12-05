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

The referee speaks the CodinGame runner protocol on stdin and stdout, so it
can be used by local game runners such as cg-brutaltester:

  java -jar cg-brutaltester.jar -r "cg-tron-battle" -p1 "./bot1" -p2 "./bot2"

CodinGame never published its referee for this game. This is a Go port of
the C# referee from eulerscheZahl's RefereeCollection (TronReferee.cs):
given the same seed and the same bot outputs, it gives players the same
input and the same ranking. That referee differs from CodinGame's game in
places, and the port keeps its behaviour:

  - In each player line "X0 Y0 X1 Y1", X0 Y0 is the cycle's previous
    position, not its starting position.
  - Only the first word of a player's line counts, split on spaces. It is
    compared to UP, DOWN, LEFT and RIGHT after converting it to upper case
    (en-US rules, so "rıght" with a dotless i is RIGHT). Anything else
    loses.
  - A blank output line crashes the C# referee, so this one stops without
    scores too.
  - The game ends only between rounds: when a round leaves one cycle, the
    players after the last crash still move in it, and the last one to
    crash ranks first.
  - There is no round limit; the grid fills up after 600 moves at most.

Players
  2 to 4 players, like CodinGame. Other counts also run: with 0 or 1 player
  the game ends at once.

Game parameters
  The runner may send this as a properties line (key=value) after the
  player count in [[INIT]]:

    seed=<int>    random seed for the starting positions; a negative seed
                  or none means a seed taken from the clock. A value that
                  is not a 32-bit integer stops the referee without scores,
                  as it crashes the C# one.

Timeouts
  A player who times out (1000 ms for its first move, then 100 ms) loses as
  if it had sent an invalid move. The C# referee has no timeouts.

Scores
  The winner scores (players - 1), the next one (players - 2), and so on
  down to 0 for the first one out.

Replaying a game
  At the end, the referee prints the seed in an [[UINPUT]] block. Sending it
  back as the seed parameter replays the same game.
`

func main() {
	cli.Main("cg-tron-battle", usage, tronbattle.Run)
}
