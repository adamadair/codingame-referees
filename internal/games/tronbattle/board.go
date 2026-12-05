package tronbattle

import (
	"fmt"
	"slices"

	"github.com/adamadair/codingame-referees/internal/dotnet"
)

// Board is TronReferee.Board. The C# Tick plays a whole round; here it is
// split into startRound, input and move so that the runner can ask for one
// player at a time. Draw (the PNG frames) is not ported.
type Board struct {
	activePlayers []*Player
	deadPlayers   []*Player
	playerCount   int
	Grid          [WIDTH][HEIGHT]int

	random *dotnet.Random
	round  int
	// turnOrder is Tick's activePlayers.ToList(): the players still to move
	// this round, in seat order. A player removed during the round keeps
	// its place, so it doesn't change who moves; only the mover can die.
	turnOrder []*Player
}

const (
	WIDTH  = 30
	HEIGHT = 20
)

// NewBoard is the Board constructor. C# replaces its static Random with
// new Random(seed) only when seed >= 0; the caller always gives a seed
// here (see Referee.initGame).
func NewBoard(playerCount int, seed int32) *Board {
	b := &Board{random: dotnet.NewRandom(seed)}
	b.playerCount = playerCount
	for i := 0; i < playerCount; i++ {
		b.activePlayers = append(b.activePlayers, newPlayer(i, b.random, b))
	}
	return b
}

// startRound begins one call of Tick: it snapshots the active players.
func (b *Board) startRound() {
	b.turnOrder = slices.Clone(b.activePlayers)
}

// endRound is the end of Tick.
func (b *Board) endRound() { b.round++ }

// input is what Tick prints between "###Input" and "###Output" for p.
func (b *Board) input(p *Player) []string {
	lines := []string{fmt.Sprintf("%d %d", b.playerCount, p.ID)}
	for i := 0; i < b.playerCount; i++ {
		var toPrint *Player
		for _, pl := range b.activePlayers {
			if pl.ID == i {
				toPrint = pl
				break
			}
		}
		if toPrint == nil {
			lines = append(lines, "-1 -1 -1 -1")
		} else {
			lines = append(lines, toPrint.String())
		}
	}
	return lines
}

// move is the rest of Tick's loop body for p, given the word the player
// sent; a timeout is passed as ok == false and loses like an invalid move.
func (b *Board) move(p *Player, action string, ok bool) {
	if !ok || !p.Move(action, b) {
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

// Play reports whether another round is played. It is only checked
// between rounds: when a round leaves one player alive, the players after
// the last death still move in that round, and may die too.
func (b *Board) Play() bool {
	return len(b.activePlayers) > 1
}

// DeclareWinner returns the player IDs that "###End" prints, winner first:
// the survivors in seat order, then the dead, last to die first.
func (b *Board) DeclareWinner() []int {
	b.deadPlayers = append(b.deadPlayers, b.activePlayers...)
	slices.Reverse(b.deadPlayers)
	ids := make([]int, len(b.deadPlayers))
	for i, d := range b.deadPlayers {
		ids[i] = d.ID
	}
	return ids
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
