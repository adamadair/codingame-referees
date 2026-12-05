package tronbattle

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/adamadair/codingame-referees/internal/dotnet"
)

// Board is TronReferee.Board. Draw (the PNG frames written when a folder
// is given on the command line) is not ported.
type Board struct {
	activePlayers []*Player
	deadPlayers   []*Player
	playerCount   int
	Grid          [WIDTH][HEIGHT]int
	round         int
}

const (
	WIDTH  = 30
	HEIGHT = 20
)

// NewBoard is the Board constructor. random is the static Board.random,
// which the referee replaces with new Random(seed) when seed >= 0 and
// otherwise keeps from game to game.
func NewBoard(playerCount int, random *dotnet.Random) *Board {
	b := &Board{}
	b.playerCount = playerCount
	for i := 0; i < playerCount; i++ {
		b.activePlayers = append(b.activePlayers, newPlayer(i, random, b))
	}
	return b
}

// Tick plays one round: each player still in the game at its start moves
// once, in seat order. It returns errEndOfInput when a player's line is
// missing, where C# crashes on null.Split.
func (b *Board) Tick(con *console) error {
	for _, p := range slices.Clone(b.activePlayers) {
		con.WriteLine("###Input " + strconv.Itoa(p.ID))
		con.WriteLine(fmt.Sprintf("%d %d", b.playerCount, p.ID))
		for i := 0; i < b.playerCount; i++ {
			var toPrint *Player
			for _, pl := range b.activePlayers {
				if pl.ID == i {
					toPrint = pl
					break
				}
			}
			if toPrint == nil {
				con.WriteLine("-1 -1 -1 -1")
			} else {
				con.WriteLine(toPrint.String())
			}
		}
		con.WriteLine("###Output " + strconv.Itoa(p.ID) + " 1")

		line, err := con.ReadLine()
		if err != nil {
			return err
		}
		var words []string
		for _, w := range strings.Split(line, " ") {
			if w != "" {
				words = append(words, w)
			}
		}
		if len(words) == 0 {
			// Split(" ", RemoveEmptyEntries)[0] on a blank line.
			panic("System.IndexOutOfRangeException: Index was outside the bounds of the array.")
		}
		action := words[0]
		if !p.Move(action, b) {
			b.activePlayers = slices.DeleteFunc(b.activePlayers, func(q *Player) bool { return q == p })
			b.deadPlayers = append(b.deadPlayers, p)
			for x := 0; x < WIDTH; x++ {
				for y := 0; y < HEIGHT; y++ {
					if b.Grid[x][y] == p.ID+1 {
						b.Grid[x][y] = 0
					}
				}
			}
		}
	}
	b.round++
	return nil
}

// Play reports whether another round is played. It is only checked
// between rounds: when a round leaves one player alive, the players after
// the last death still move in that round, and may die too.
func (b *Board) Play() bool {
	return len(b.activePlayers) > 1
}

// DeclareWinner prints the ranking, winner first: the survivors in
// reverse seat order, then the dead, last to die first.
func (b *Board) DeclareWinner(con *console) {
	b.deadPlayers = append(b.deadPlayers, b.activePlayers...)
	slices.Reverse(b.deadPlayers)
	ids := make([]string, len(b.deadPlayers))
	for i, d := range b.deadPlayers {
		ids[i] = strconv.Itoa(d.ID)
	}
	con.WriteLine("###End " + strings.Join(ids, " "))
}

// Player is TronReferee.Player.
type Player struct {
	ID           int
	X, Y         int
	PrevX, PrevY int
}

// newPlayer places a player on a random free cell. Like C#, it loops
// forever when no cell is free (more than 600 players).
func newPlayer(id int, random *dotnet.Random, board *Board) *Player {
	p := &Player{ID: id}
	x, y := -1, -1
	for {
		x = int(random.NextN(WIDTH))
		y = int(random.NextN(HEIGHT))
		if board.Grid[x][y] == 0 {
			break
		}
	}
	board.Grid[x][y] = id + 1
	p.X = x
	p.Y = y
	p.PrevX = x
	p.PrevY = y
	return p
}

var (
	offset     = [4][2]int{{0, 1}, {1, 0}, {0, -1}, {-1, 0}}
	directions = []string{"DOWN", "RIGHT", "UP", "LEFT"}
)

// Move moves the player one cell. It returns false for an unknown
// direction (compared after ToUpper, in the en-US culture), a move off the
// grid or onto any trail, the player's own included.
func (p *Player) Move(dir string, board *Board) bool {
	index := slices.Index(directions, dotnet.ToUpper(dir))
	if index == -1 {
		return false
	}
	x := p.X + offset[index][0]
	y := p.Y + offset[index][1]
	if x < 0 || x >= WIDTH || y < 0 || y >= HEIGHT || board.Grid[x][y] != 0 {
		return false
	}
	board.Grid[x][y] = p.ID + 1
	p.PrevX = p.X
	p.X = x
	p.PrevY = p.Y
	p.Y = y
	return true
}

// String is Player.ToString. The first pair is the previous position, not
// the starting position that CodinGame's Tron Battle sends.
func (p *Player) String() string {
	return fmt.Sprintf("%d %d %d %d", p.PrevX, p.PrevY, p.X, p.Y)
}
