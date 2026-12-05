// Command cg-game-of-drones is a referee for the CodinGame game Game of
// Drones, ported from the official Java referee. Run it with -h for usage.
package main

import (
	"github.com/adamadair/codingame-referees/internal/cli"
	"github.com/adamadair/codingame-referees/internal/games/gameofdrones"
)

const usage = `cg-game-of-drones: referee for the CodinGame game "Game of Drones"

Usage:
  cg-game-of-drones -p1 <command> -p2 <command> [-p3 <command> -p4 <command>]
      [-seed <n>] [-l <log.json>]
  cg-game-of-drones [-l logfile]

Playing games with cgarena
  With -p1 and -p2 the referee starts the bots itself and plays one game,
  like CodinGame's SDK referees. That is how cgarena runs a referee (in its
  default mode, not -o):

    cgarena -r cg-game-of-drones -p1 "python3 bot1.py" -p2 ./bot2 -n 100 -t 4 -s

  For each game cgarena adds -p1 and -p2 (and -p3, -p4), -seed and, when
  it is given -l <dir>, -l <dir>/match_<game>.json. The referee prints each
  player's score on its own line, in seat order, then the game's UINPUT
  lines, and with -l writes a JSON log with the scores, tooltips and
  summaries, which cgarena checks (-json-check) and searches for faults.

  This game takes 2 to 4 players (-p1 to -p4).
  -seed <n> stands for the game the referee draws by default from seed n:
  it sends nbZones (2 per player), nbDrones (drawn from the seed) and
  gameSeed=<n>. The UINPUT lines (nbZones, nbDrones, gameSeed) have no
  "seed=" line, so cgarena can't check the seed. Without -seed the referee
  draws the game from the clock. Other game parameters can't be set this
  way. This game's referee shows no tooltips, so -fault-pattern finds
  nothing.

  Bot commands are split on spaces and run without a shell. A bot has
  1000 ms for its first answer and 150 ms for each one after
  that. A bot that answers late, or exits, times out as on CodinGame and
  plays no more turns. Bot stderr goes to the referee's stderr, each line
  prefixed with "Player <n>: ", which cgarena saves with -l.

Runner protocol
  Without -p1, the referee speaks the CodinGame runner protocol ([[INIT]],
  [[GET_GAME_INFO]], ...) on stdin and stdout, which cg-brutaltester's
  default mode drives:

  java -jar cg-brutaltester.jar -r "cg-game-of-drones" -p1 "./bot1" -p2 "./bot2"

It is a Go port of the official Java referee. Given the same parameters and
the same bot outputs, it plays exactly the same game.

Game parameters
  The runner may send up to three parameter lines after the player count in
  [[INIT]]. They are read by position and only the part after "=" matters:

    nbZones=<1-8>      number of zones (default: 2 per player)
    nbDrones=<1-20>    drones per player (default: 3, 5, 7, 9 or 11, random)
    gameSeed=<long>    random seed for the map (default: current time)

  Send all three or none. Any other parameters, or values out of range, end
  the game at once with every score at 0.

Replaying a game
  At the end, the referee prints the three lines above in an [[UINPUT]]
  block. Sending them back as parameters replays the same map.
`

func main() {
	cli.MainArena("cg-game-of-drones", usage, gameofdrones.Run, cli.Arena{SeedParams: gameofdrones.SeedParams})
}
