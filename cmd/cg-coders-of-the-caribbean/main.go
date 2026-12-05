// Command cg-coders-of-the-caribbean is a referee for the CodinGame game
// Coders of the Caribbean, ported from the official Java referee. Run it
// with -h for usage.
package main

import (
	"github.com/adamadair/codingame-referees/internal/cli"
	"github.com/adamadair/codingame-referees/internal/games/caribbean"
)

const usage = `cg-coders-of-the-caribbean: referee for the CodinGame game "Coders of the Caribbean"

Usage:
  cg-coders-of-the-caribbean -p1 <command> -p2 <command> [-p3 <command> -p4 <command>]
      [-seed <n>] [-l <log.json>]
  cg-coders-of-the-caribbean [-l logfile]

Playing games with cgarena
  With -p1 and -p2 the referee starts the bots itself and plays one game,
  like CodinGame's SDK referees. That is how cgarena runs a referee (in its
  default mode, not -o):

    cgarena -r cg-coders-of-the-caribbean -p1 "python3 bot1.py" -p2 ./bot2 -n 100 -t 4 -s

  For each game cgarena adds -p1 and -p2 (and -p3, -p4), -seed and, when
  it is given -l <dir>, -l <dir>/match_<game>.json. The referee prints each
  player's score on its own line, in seat order, then the game's UINPUT
  lines, and with -l writes a JSON log with the scores, tooltips and
  summaries, which cgarena checks (-json-check) and searches for faults.

  This game takes 2 players (-p1 and -p2).
  -seed <n> is sent as the seed=<n> parameter, and the UINPUT lines include
  that seed=<n>, which cgarena checks. Without -seed the referee picks a
  seed and prints it there. Other game parameters can't be set this way.

  Bot commands are split on spaces and run without a shell. A bot has
  1000 ms for its first answer and 50 ms for each one after
  that. A bot that answers late, or exits, times out as on CodinGame and
  plays no more turns. Bot stderr goes to the referee's stderr, each line
  prefixed with "Player <n>: ", which cgarena saves with -l.

  Timeouts and invalid moves show as tooltips such as "$0: timeout!" and
  "$1: invalid action", so cgarena -fault-pattern 'timeout|invalid' counts
  them.

Runner protocol
  Without -p1, the referee speaks the CodinGame runner protocol ([[INIT]],
  [[GET_GAME_INFO]], ...) on stdin and stdout, which cg-brutaltester's
  default mode drives:

  java -jar cg-brutaltester.jar -r "cg-coders-of-the-caribbean" -p1 "./bot1" -p2 "./bot2"

It is a Go port of the official Java referee at league level 3 (the final
league: up to 3 ships, mines, cannons, speed 2). Given the same parameters
and the same bot outputs, it plays exactly the same game. The game is for
2 players.

Game parameters
  The runner may send these as properties lines (key=value) after the
  player count in [[INIT]], in any order. Each is optional:

    seed=<long>              random seed for the map (default: random)
    shipsPerPlayer=<1-3>     ships per player (default: random)
    mineCount=<5-10>         mines to place (default: random)
    barrelCount=<10-26>      rum barrels to place (default: random)

  Values out of range are clamped, and values that aren't whole numbers are
  replaced by the random default. Mines and barrels are placed in mirrored
  pairs, so the final counts can be one higher than asked.

Replaying a game
  At the end, the referee prints the parameters it actually used in an
  [[UINPUT]] block. Sending them back as parameters replays the same map.
`

func main() {
	cli.MainArena("cg-coders-of-the-caribbean", usage, caribbean.Run, cli.Arena{})
}
