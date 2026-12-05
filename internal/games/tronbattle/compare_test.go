package tronbattle

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/adamadair/codingame-referees/internal/dotnet"
	"github.com/adamadair/codingame-referees/internal/harness"
	"github.com/adamadair/codingame-referees/internal/jrandom"
)

// csharpExe is the compiled C# referee, or "" when mono or the
// RefereeCollection is unavailable.
var csharpExe string

func TestMain(m *testing.M) {
	code, cleanup := setupCSharp()
	if code == 0 {
		code = m.Run()
	}
	cleanup()
	os.Exit(code)
}

// setupCSharp compiles the unchanged C# referee once. System.Drawing is
// only needed to compile it: the PNG frames are drawn only when a folder
// is given on the command line.
func setupCSharp() (int, func()) {
	src, ok := harness.RefereeCollectionDir()
	if !ok || !harness.MonoAvailable() {
		return 0, func() {}
	}
	dir, err := os.MkdirTemp("", "tronbattle-csharp")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1, func() {}
	}
	cleanup := func() { os.RemoveAll(dir) }
	exe := filepath.Join(dir, "TronReferee.exe")
	if err := harness.CompileCSharp(context.Background(), exe, []string{"System.Drawing"},
		filepath.Join(src, "Tron", "TronReferee.cs")); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1, cleanup
	}
	csharpExe = exe
	return 0, cleanup
}

func requireCSharp(t *testing.T) {
	t.Helper()
	if csharpExe == "" {
		t.Skipf("mono/mcs or the RefereeCollection are unavailable (set %s)", harness.RefereeCollectionEnv)
	}
}

// tronBot plays one player. It keeps its own copy of the grid from the
// positions it is given. script overrides a turn: "timeout", or a literal
// line to send.
type tronBot struct {
	strategy string // "space", "straight" or "random"
	script   map[int]string
	seed     int64

	turn   int
	grid   [WIDTH][HEIGHT]int
	trails [][][2]int
	dead   []bool
	dir    int
	rand   *jrandom.Random
}

func (b *tronBot) Play(input []string, expected int) []string {
	defer func() { b.turn++ }()
	var n, me int
	fmt.Sscanf(input[0], "%d %d", &n, &me)
	if b.turn == 0 {
		b.trails = make([][][2]int, n)
		b.dead = make([]bool, n)
		b.rand = jrandom.New(b.seed*7919 + int64(me))
		b.dir = int(b.seed+int64(me)) % 4
	}
	var x, y int
	for i := range n {
		var x0, y0, x1, y1 int
		fmt.Sscanf(input[1+i], "%d %d %d %d", &x0, &y0, &x1, &y1)
		if x1 < 0 {
			if !b.dead[i] {
				for _, c := range b.trails[i] {
					b.grid[c[0]][c[1]] = 0
				}
				b.dead[i] = true
			}
			continue
		}
		for _, c := range [][2]int{{x0, y0}, {x1, y1}} {
			if b.grid[c[0]][c[1]] == 0 {
				b.grid[c[0]][c[1]] = i + 1
				b.trails[i] = append(b.trails[i], c)
			}
		}
		if i == me {
			x, y = x1, y1
		}
	}

	if s, ok := b.script[b.turn]; ok {
		if s == "timeout" {
			return nil
		}
		return []string{s}
	}
	out := make([]string, expected)
	out[0] = b.command(x, y)
	return out
}

func (b *tronBot) free(x, y int) bool {
	return x >= 0 && x < WIDTH && y >= 0 && y < HEIGHT && b.grid[x][y] == 0
}

// area counts the free cells reachable from (x, y).
func (b *tronBot) area(x, y int) int {
	seen := map[[2]int]bool{}
	stack := [][2]int{{x, y}}
	for len(stack) > 0 {
		c := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if seen[c] || !b.free(c[0], c[1]) {
			continue
		}
		seen[c] = true
		for _, o := range offset {
			stack = append(stack, [2]int{c[0] + o[0], c[1] + o[1]})
		}
	}
	return len(seen)
}

func (b *tronBot) pick(n int) int { return int(b.rand.NextIntN(int32(n))) }

// spellings are ways to write each direction that the referee accepts.
var spellings = [4][]string{
	{"DOWN", "down", "Down", "DOWN and out", "  DOWN"},
	{"RIGHT", "right", "rıght", "RIGHT  now", "rIgHt"},
	{"UP", "up", "Up", "UP "[:2], "UP  UP"},
	{"LEFT", "left", "Left", "LEFT msg", "lefT"},
}

// invalid are lines that lose.
var invalid = []string{"NORTH", "ſ", "UP\t", "U P", "\tLEFT", "LEFT,", "rİght", "WAIT", "DOWNN", " UP"}

func (b *tronBot) command(x, y int) string {
	switch b.strategy {
	case "space":
		best, bestArea := 2, -1
		for d, o := range offset {
			if a := b.area(x+o[0], y+o[1]); b.free(x+o[0], y+o[1]) && a > bestArea {
				best, bestArea = d, a
			}
		}
		return spellings[best][b.turn%len(spellings[best])]
	case "straight":
		for range 4 {
			if b.free(x+offset[b.dir][0], y+offset[b.dir][1]) {
				break
			}
			b.dir = (b.dir + 1) % 4
		}
		return directions[b.dir]
	default: // random
		if b.pick(40) == 0 {
			return invalid[b.pick(len(invalid))]
		}
		d := b.pick(4)
		if !b.free(x+offset[d][0], y+offset[d][1]) && b.pick(4) != 0 {
			for k := range 4 { // usually avoid walls, sometimes not
				if dd := (d + k) % 4; b.free(x+offset[dd][0], y+offset[dd][1]) {
					d = dd
					break
				}
			}
		}
		return spellings[d][b.pick(len(spellings[d]))]
	}
}

type scenario struct {
	name       string
	players    int
	params     []string
	strategies []string
	scripts    map[int]map[int]string // player -> turn -> line
	crash      bool                   // both referees stop without a ranking
}

func (s scenario) config(seed int64) harness.Config {
	cfg := harness.Config{PlayerCount: s.players, Params: s.params}
	for i := range s.players {
		cfg.Bots = append(cfg.Bots, &tronBot{
			strategy: s.strategies[i%len(s.strategies)],
			script:   s.scripts[i],
			seed:     seed,
		})
	}
	return cfg
}

func scenarios() []scenario {
	var list []scenario
	pairings := [][]string{
		{"space", "space"}, {"space", "straight"}, {"straight", "random"},
		{"random", "space"}, {"space", "random"}, {"straight", "straight"}, {"random", "random"},
	}
	for seed := range 30 {
		p := pairings[seed%len(pairings)]
		list = append(list, scenario{name: fmt.Sprintf("seed%d_%s_%s", seed, p[0], p[1]), players: 2,
			params: []string{"seed=" + strconv.Itoa(seed*7+1)}, strategies: p})
	}
	for seed := range 8 {
		list = append(list,
			scenario{name: fmt.Sprintf("three_%d", seed), players: 3, params: []string{"seed=" + strconv.Itoa(100+seed)},
				strategies: []string{"space", "random", "straight"}[seed%3:]},
			scenario{name: fmt.Sprintf("four_%d", seed), players: 4, params: []string{"seed=" + strconv.Itoa(200+seed)},
				strategies: []string{"random", "space", "straight", "space", "random"}[seed%2:]})
	}
	all := []string{"space", "random", "straight"}
	list = append(list,
		scenario{name: "zero_players", players: 0, params: []string{"seed=5"}},
		scenario{name: "one_player", players: 1, params: []string{"seed=5"}, strategies: all},
		scenario{name: "five_players", players: 5, params: []string{"seed=6"}, strategies: all},
		scenario{name: "eight_players", players: 8, params: []string{"seed=7"}, strategies: all},

		scenario{name: "seed_zero", players: 2, params: []string{"seed=0"}, strategies: all},
		scenario{name: "seed_max", players: 2, params: []string{"seed=2147483647"}, strategies: all},
		scenario{name: "seed_plus", players: 2, params: []string{"seed=+7"}, strategies: all},
		scenario{name: "seed_spaces", players: 3, params: []string{"seed= 9 "}, strategies: all},
		scenario{name: "seed_leading_zeros", players: 2, params: []string{"seed=0042"}, strategies: all},
		scenario{name: "seed_mseed", players: 2, params: []string{"seed=161803398"}, strategies: all},
		scenario{name: "seed_bad", players: 2, params: []string{"seed=abc"}, strategies: all, crash: true},
		scenario{name: "seed_overflow", players: 2, params: []string{"seed=2147483648"}, strategies: all, crash: true},
		scenario{name: "seed_empty", players: 2, params: []string{"seed="}, strategies: all, crash: true},
		scenario{name: "seed_hex", players: 2, params: []string{"seed=0x10"}, strategies: all, crash: true},

		scenario{name: "timeout_first_turn", players: 2, params: []string{"seed=11"}, strategies: all,
			scripts: map[int]map[int]string{0: {0: "timeout"}}},
		scenario{name: "timeout_later", players: 3, params: []string{"seed=12"}, strategies: all,
			scripts: map[int]map[int]string{1: {5: "timeout"}}},
		scenario{name: "timeouts_end_game", players: 3, params: []string{"seed=13"}, strategies: all,
			scripts: map[int]map[int]string{0: {3: "timeout"}, 1: {3: "timeout"}}},
		scenario{name: "everyone_dies_in_round", players: 3, params: []string{"seed=14"}, strategies: all,
			scripts: map[int]map[int]string{0: {2: "NO"}, 1: {2: "NO"}, 2: {2: "NO"}}},
		scenario{name: "blank_line", players: 2, params: []string{"seed=15"}, strategies: all,
			scripts: map[int]map[int]string{1: {1: ""}}, crash: true},
		scenario{name: "spaces_line", players: 2, params: []string{"seed=16"}, strategies: all,
			scripts: map[int]map[int]string{0: {2: "   "}}, crash: true},
		scenario{name: "tab_line", players: 2, params: []string{"seed=17"}, strategies: all,
			scripts: map[int]map[int]string{0: {2: "\t"}}},
		scenario{name: "dotless_i", players: 2, params: []string{"seed=18"}, strategies: []string{"straight"},
			scripts: map[int]map[int]string{0: {0: "rıght", 1: "rıght", 2: "lEFT"}, 1: {0: "LEFT x", 1: "ſUP"}}},
	)
	return list
}

type stats struct {
	games, moves, timeouts, invalid, crashes, accepted, allDead, clears atomic.Int64
}

// goReferee runs the port and gathers statistics from its final board.
func goReferee(clock int64, st *stats) func(io.Reader, io.Writer, io.Writer) {
	return func(in io.Reader, out, errOut io.Writer) {
		r := &Referee{Clock: func() int64 { return clock }}
		if err := r.Run(in, out); err != nil {
			fmt.Fprintln(errOut, err)
		}
		if st != nil && r.done {
			st.games.Add(1)
			if len(r.board.activePlayers) == 0 {
				st.allDead.Add(1)
			}
		}
	}
}

// gameEvents drops the runner-only events, which the C# referee has no
// counterpart for.
func gameEvents(t *harness.Transcript) *harness.Transcript {
	c := *t
	c.Events = slices.DeleteFunc(slices.Clone(t.Events), func(e harness.Event) bool {
		return e.Kind == "INFO" || e.Kind == "UINPUT"
	})
	return &c
}

// compare checks a game, or for a crash, that both referees stopped
// without a ranking after the same events.
func compare(s scenario, want, got *harness.Transcript) error {
	got = gameEvents(got)
	if !s.crash {
		return harness.Compare(want, got)
	}
	if want.Finished || got.Finished {
		return fmt.Errorf("expected a crash: C# finished=%v, Go finished=%v\nC# stderr: %s", want.Finished, got.Finished, want.Stderr)
	}
	want.Finished, got.Finished = true, true
	return harness.Compare(want, got)
}

// countEvents gathers statistics from a transcript: how players lost.
func countEvents(t *harness.Transcript, st *stats) {
	for i, e := range t.Events {
		switch e.Kind {
		case "TIMEOUT":
			st.timeouts.Add(1)
		case "OUTPUT":
			st.moves.Add(1)
			// The first word, split on spaces only, as the referee reads it.
			word := slices.DeleteFunc(strings.Split(e.Lines[0], " "), func(w string) bool { return w == "" })
			valid := len(word) > 0 && slices.Contains(directions, dotnet.ToUpper(word[0]))
			if !valid {
				st.invalid.Add(1)
			} else if !slices.Contains(directions, word[0]) && !died(t.Events[i+1:], e.Player) {
				st.accepted.Add(1)
			}
		}
	}
}

// died reports whether the next input shows player p out.
func died(rest []harness.Event, p int) bool {
	for _, e := range rest {
		if e.Kind == "INPUT" {
			return e.Lines[1+p] == "-1 -1 -1 -1"
		}
	}
	return true
}

func TestMatchesCSharp(t *testing.T) {
	requireCSharp(t)
	ctx := context.Background()
	var st stats
	t.Run("scenarios", func(t *testing.T) {
		for i, s := range scenarios() {
			t.Run(s.name, func(t *testing.T) {
				t.Parallel()
				want, _ := harness.RunCollectionCommand(ctx, harness.MonoCommand(ctx, csharpExe), s.config(int64(i)), []string{"TIMEOUT"})
				got, _ := harness.RunFunc(ctx, goReferee(0, &st), s.config(int64(i)))
				finished := want.Finished
				if err := compare(s, want, got); err != nil {
					t.Fatal(err)
				}
				if s.crash {
					st.crashes.Add(1)
				}
				countEvents(want, &st)
				t.Logf("finished=%v, %d events, scores %q", finished, len(want.Events), want.Scores())
			})
		}
	})
	t.Logf("games %d, moves %d, timeouts %d, invalid words %d, odd spellings accepted %d, all dead at the end %d, crashes %d",
		st.games.Load(), st.moves.Load(), st.timeouts.Load(), st.invalid.Load(), st.accepted.Load(), st.allDead.Load(), st.crashes.Load())
	for name, n := range map[string]int64{"timeout": st.timeouts.Load(), "invalid word": st.invalid.Load(),
		"odd spelling": st.accepted.Load(), "all-dead ending": st.allDead.Load(), "crash": st.crashes.Load()} {
		if n == 0 {
			t.Errorf("no %s happened; the scenarios don't exercise it", name)
		}
	}
}

// TestReplayFromUINPUT plays games without a seed (and with a negative
// one), then checks that the seed printed in UINPUT replays them, in Go and
// in C#.
func TestReplayFromUINPUT(t *testing.T) {
	requireCSharp(t)
	ctx := context.Background()
	for i, c := range []struct {
		clock  int64
		params []string
	}{{1733000000123, nil}, {42, []string{"seed=-5"}}, {1<<31 + 77, nil}} {
		s := scenario{players: 3, params: c.params, strategies: []string{"space", "random", "straight"}}
		first, err := harness.RunFunc(ctx, goReferee(c.clock, nil), s.config(int64(i)))
		if err != nil || !first.Finished {
			t.Fatalf("clock %d: %v", c.clock, err)
		}
		var uinput []string
		for _, e := range first.Events {
			if e.Kind == "UINPUT" {
				uinput = e.Lines
			}
		}
		if len(uinput) != 1 || uinput[0] != "seed="+strconv.FormatInt(c.clock&0x7fffffff, 10) {
			t.Fatalf("clock %d: UINPUT %q", c.clock, uinput)
		}
		s.params = uinput
		replay, _ := harness.RunFunc(ctx, goReferee(0, nil), s.config(int64(i)))
		if err := harness.Compare(first, replay); err != nil {
			t.Fatalf("clock %d: Go replay: %v", c.clock, err)
		}
		cs, _ := harness.RunCollectionCommand(ctx, harness.MonoCommand(ctx, csharpExe), s.config(int64(i)), []string{"TIMEOUT"})
		if err := harness.Compare(cs, gameEvents(first)); err != nil {
			t.Fatalf("clock %d: C# replay: %v", c.clock, err)
		}
	}
}

// TestNextPlayerInfo checks what only the runner protocol has: each
// NEXT_PLAYER_INFO names the player whose input it follows, expects one
// line, and allows 1000 ms in the first round and 100 ms after.
func TestNextPlayerInfo(t *testing.T) {
	s := scenario{players: 3, params: []string{"seed=3"}, strategies: []string{"space"}}
	tr, err := harness.RunFunc(context.Background(), goReferee(0, nil), s.config(0))
	if err != nil || !tr.Finished {
		t.Fatal(err)
	}
	var turns int
	for i, e := range tr.Events {
		if e.Kind != "INFO" {
			continue
		}
		in := tr.Events[i-1]
		want := "100"
		if turns < 3 {
			want = "1000"
		}
		if in.Kind != "INPUT" || e.Lines[0] != strconv.Itoa(e.Player) || e.Lines[1] != "1" || e.Lines[2] != want ||
			!strings.HasSuffix(in.Lines[0], " "+e.Lines[0]) {
			t.Fatalf("turn %d: input %v, info %q", turns, in, e.Lines)
		}
		turns++
	}
	if turns < 20 {
		t.Errorf("only %d turns", turns)
	}
}
