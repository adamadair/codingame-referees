package harness

import (
	"strconv"
	"sync"
	"time"

	"github.com/adamadair/codingame-referees/internal/arena"
)

// ArenaAgents wraps bots as arena agents, so that a game played by
// arena.Play can be compared with one played by RunFunc. The returned
// transcript records what the agents saw and answered: INPUT, OUTPUT and
// TIMEOUT events. Add the SCORES event from arena's result with
// ArenaScores before comparing.
func ArenaAgents(bots []Bot) ([]arena.Agent, *Transcript) {
	t := &Transcript{}
	var mu sync.Mutex
	agents := make([]arena.Agent, len(bots))
	for i, b := range bots {
		agents[i] = &botAgent{player: i, bot: b, t: t, mu: &mu}
	}
	return agents, t
}

// ArenaScores adds the SCORES event that matches res to t, in the runner
// protocol's form, and marks t finished.
func ArenaScores(t *Transcript, res *arena.Result) {
	lines := make([]string, len(res.Scores))
	for i, s := range res.Scores {
		lines[i] = itoa(i) + " " + itoa(s)
	}
	t.Events = append(t.Events, Event{Kind: "SCORES", Player: -1, Lines: lines})
	t.Finished = true
}

// GameEvents returns t with only INPUT, OUTPUT, TIMEOUT and SCORES events:
// what ArenaAgents records.
func GameEvents(t *Transcript) *Transcript {
	c := *t
	c.Events = nil
	for _, e := range t.Events {
		switch e.Kind {
		case "INPUT", "OUTPUT", "TIMEOUT", "SCORES":
			c.Events = append(c.Events, e)
		}
	}
	return &c
}

type botAgent struct {
	player  int
	bot     Bot
	pending []string
	t       *Transcript
	mu      *sync.Mutex
}

func (a *botAgent) Send(lines []string) { a.pending = append(a.pending, lines...) }

func (a *botAgent) Receive(n int, _ time.Duration) ([]string, bool) {
	input := a.pending
	a.pending = nil
	a.mu.Lock()
	a.t.Events = append(a.t.Events, Event{Kind: "INPUT", Player: a.player, Lines: input})
	a.mu.Unlock()
	out := a.bot.Play(input, n)
	a.mu.Lock()
	defer a.mu.Unlock()
	if out == nil {
		a.t.Events = append(a.t.Events, Event{Kind: "TIMEOUT", Player: a.player})
		return nil, false
	}
	a.t.Events = append(a.t.Events, Event{Kind: "OUTPUT", Player: a.player, Lines: out})
	return out, true
}

func (a *botAgent) Stop() {}

func itoa(i int) string { return strconv.Itoa(i) }
