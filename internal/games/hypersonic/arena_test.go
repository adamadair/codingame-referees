package hypersonic

import (
	"context"
	"io"
	"testing"

	"sync/atomic"

	"github.com/adamadair/codingame-referees/internal/arena"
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
			want, _ := harness.RunFunc(ctx, goReferee(0, new(atomic.Int64)), s.config(int64(i)))
			cfg := s.config(int64(i))
			agents, got := harness.ArenaAgents(cfg.Bots)
			res, err := arena.Play(func(in io.Reader, out io.Writer) error {
				(goReferee(0, new(atomic.Int64)))(in, out, io.Discard)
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
