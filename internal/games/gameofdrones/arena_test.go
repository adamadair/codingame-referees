package gameofdrones_test

import (
	"context"
	"io"
	"testing"

	"github.com/adamadair/codingame-referees/internal/arena"
	"github.com/adamadair/codingame-referees/internal/games/gameofdrones"
	"github.com/adamadair/codingame-referees/internal/harness"
)

// TestArenaPlaysTheSameGame plays every scenario through arena.Play, which
// the command's cgarena mode uses, and checks that the bots see and answer
// the same things and the game ends with the same scores as when the
// harness drives the referee. Games that crash must fail in arena.Play too.
func TestArenaPlaysTheSameGame(t *testing.T) {
	ctx := context.Background()
	for i, s := range scenarios() {
		t.Run(s.name, func(t *testing.T) {
			t.Parallel()
			want, _ := harness.RunFunc(ctx, goReferee(0), s.config(int64(i)))
			cfg := s.config(int64(i))
			agents, got := harness.ArenaAgents(cfg.Bots)
			res, err := arena.Play(func(in io.Reader, out io.Writer) error {
				(goReferee(0))(in, out, io.Discard)
				return nil
			}, agents, cfg.Params)
			if !want.Finished {
				if err == nil {
					t.Fatalf("the harness game crashed but arena.Play gave scores %v", res.Scores)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			harness.ArenaScores(got, res)
			if err := harness.Compare(harness.GameEvents(want), got); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// TestSeedParamsPlayTheDefaultGame checks cgarena's -seed for Game of
// Drones: the parameters SeedParams gives play the same game as the
// referee's default, drawn from that seed when no parameters are sent.
func TestSeedParamsPlayTheDefaultGame(t *testing.T) {
	ctx := context.Background()
	for i, seed := range []int64{1, 42, 1733000000123, -7} {
		for players := 2; players <= 4; players++ {
			s := scenario{bots: []string{"nearest", "spread", "random", "nearest"}[:players]}
			want, _ := harness.RunFunc(ctx, goReferee(seed), s.config(int64(i)))
			s.params = gameofdrones.SeedParams(seed, players)
			got, _ := harness.RunFunc(ctx, goReferee(0), s.config(int64(i)))
			if err := harness.Compare(want, got); err != nil {
				t.Fatalf("seed %d, %d players: %v", seed, players, err)
			}
		}
	}
}
