// Command cg-hypersonic is a referee for the CodinGame game Hypersonic,
// ported from the official Java referee. Run it with -h for usage.
package main

import (
	"github.com/adamadair/codingame-referees/internal/cli"
	"github.com/adamadair/codingame-referees/internal/games/hypersonic"
)

const usage = `cg-hypersonic: referee for the CodinGame game "Hypersonic"

Usage:
  cg-hypersonic -p1 <command> -p2 <command> [-p3 <command> -p4 <command>]
      [-seed <n>] [-l <log.json>]
  cg-hypersonic [-l logfile]

Playing games with cgarena
  With -p1 and -p2 the referee starts the bots itself and plays one game,
  like CodinGame's SDK referees. That is how cgarena runs a referee (in its
  default mode, not -o):

    cgarena -r cg-hypersonic -p1 "python3 bot1.py" -p2 ./bot2 -n 100 -t 4 -s

  For each game cgarena adds -p1 and -p2 (and -p3, -p4), -seed and, when
  it is given -l <dir>, -l <dir>/match_<game>.json. The referee prints each
  player's score on its own line, in seat order, then the game's UINPUT
  lines, and with -l writes a JSON log with the scores, tooltips and
  summaries, which cgarena checks (-json-check) and searches for faults.

  This game takes 2 to 4 players (-p1 to -p4).
  -seed <n> is sent as the seed=<n> parameter, and the UINPUT lines include
  that seed=<n>, which cgarena checks. Without -seed the referee picks a
  seed and prints it there. Other game parameters can't be set this way.

  Bot commands are split on spaces and run without a shell. A bot has
  1000 ms for its first answer and 100 ms for each one after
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

  java -jar cg-brutaltester.jar -r "cg-hypersonic" -p1 "./bot1" -p2 "./bot2"

It is a Go port of the official Java referee. Given the same parameters and
the same bot outputs, it plays exactly the same game. The game is for 2 to 4
players, who start in the corners.

Game parameters
  The runner may send these as properties lines (key=value) after the
  player count in [[INIT]], in any order. Each is optional, and a value
  that isn't a whole number is an init error:

    seed=<long>                      random seed for the map (default: random)
    boxes=<n>                        boxes to place, mirrored four ways
                                     (default: 30-65, random)
    GAME_VERSION=<1-4>               rules (default: 4, the final league):
                                       1  practice: no blocks, 30 boxes, no deaths
                                       2  adds items under boxes
                                       3  adds blocks and deaths; the game no
                                          longer ends when the boxes run out
                                       4  adds friendly fire, and the game ends
                                          20 rounds after the last box
    WIDTH=<n>, HEIGHT=<n>            grid size (default: 13 and 11)
    BOMB_FUSE=<n>                    turns before a bomb explodes (default: 8)
    DEFAULT_BOMB_POWER=<n>           starting blast range (default: 3)
    DEFAULT_BOMBS_PER_PLAYER=<n>     starting bombs (default: 1)

  As in the Java referee, players always start in the corners of a 13x11
  grid, even when WIDTH or HEIGHT is changed.

Replaying a game
  At the end, the referee prints the seed and box count in an [[UINPUT]]
  block. Sending them back as parameters, together with any other
  parameters the game used, replays the same map.
`

func main() {
	cli.MainArena("cg-hypersonic", usage, hypersonic.Run, cli.Arena{})
}
