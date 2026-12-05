package arena

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// The test binary doubles as the bot: "<test binary> arena-bot <mode>".
func TestMain(m *testing.M) {
	if len(os.Args) == 3 && os.Args[1] == "arena-bot" {
		runBot(os.Args[2])
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// runBot answers the toy referee: each turn it reads "<k>" and
// "turn <t>", then prints k lines of "1". The mode changes that:
// "slow" sleeps on its second turn, "exit" exits after its first, "extra"
// prints one line too many on its first, "stderr" also writes to stderr,
// and "silent" never answers.
func runBot(mode string) {
	in := bufio.NewScanner(os.Stdin)
	for turn := 0; in.Scan(); turn++ {
		k, _ := strconv.Atoi(in.Text())
		in.Scan()
		switch {
		case mode == "silent":
			continue
		case mode == "slow" && turn == 1:
			time.Sleep(2 * time.Second)
		case mode == "exit" && turn == 1:
			return
		case mode == "stderr":
			fmt.Fprintf(os.Stderr, "thinking about turn %d\nstill thinking", turn)
			fmt.Fprintln(os.Stderr)
		}
		n := k
		if mode == "extra" && turn == 0 {
			n++
		}
		for range n {
			fmt.Println(1)
		}
	}
}

func bot(mode string) string { return os.Args[0] + " arena-bot " + mode }

// toyReferee speaks the runner protocol: three rounds in which player p
// must send p+1 numbers, each worth its value. A player that times out
// scores -1 and plays no more. It shows a tooltip for each timeout and a
// summary for each turn, and echoes the seed parameter in UINPUT.
func toyReferee(in io.Reader, out io.Writer) error {
	sc := bufio.NewScanner(in)
	w := bufio.NewWriter(out)
	block := func(name string, lines ...string) {
		fmt.Fprintf(w, "[[%s] %d]\n", name, len(lines))
		for _, l := range lines {
			fmt.Fprintln(w, l)
		}
		w.Flush()
	}
	next := func() string {
		if !sc.Scan() {
			panic("input ended")
		}
		return sc.Text()
	}
	var n, current, turns int
	var scores []int
	var out_ []bool
	uinput := []string{}
	for {
		head := next()
		var cmd string
		var count int
		fmt.Sscanf(strings.NewReplacer("[[", "", "]", " ").Replace(head), "%s %d", &cmd, &count)
		switch cmd {
		case "INIT":
			n, _ = strconv.Atoi(next())
			for range count - 1 {
				if l := next(); strings.HasPrefix(l, "seed=") {
					uinput = append(uinput, l)
				}
			}
			scores = make([]int, n)
			out_ = make([]bool, n)
			current = -1
		case "GET_GAME_INFO":
			asked := false
			for turns < 3*n && !asked {
				current = (current + 1) % n
				turns++
				if out_[current] {
					continue
				}
				asked = true
				block("SUMMARY", fmt.Sprintf("turn %d: $%d plays", turns, current))
				block("NEXT_PLAYER_INPUT", strconv.Itoa(current+1), "turn "+strconv.Itoa(turns))
				block("NEXT_PLAYER_INFO", strconv.Itoa(current), strconv.Itoa(current+1), "300")
			}
			if !asked {
				block("UINPUT", uinput...)
				var s []string
				for i, v := range scores {
					s = append(s, fmt.Sprintf("%d %d", i, v))
				}
				block("SCORES", s...)
				return nil
			}
		case "SET_PLAYER_OUTPUT":
			for range count {
				v, _ := strconv.Atoi(next())
				scores[current] += v
			}
		case "SET_PLAYER_TIMEOUT":
			scores[current] = -1
			out_[current] = true
			block("TOOLTIP", fmt.Sprintf("$%d: timeout!", current), strconv.Itoa(current))
		}
	}
}

func play(t *testing.T, cfg Config) (stdout, stderr string, err error) {
	t.Helper()
	var o, e strings.Builder
	err = Main(toyReferee, cfg, &o, &e)
	return o.String(), e.String(), err
}

func TestScoresAndUInput(t *testing.T) {
	out, _, err := play(t, Config{Players: []string{bot("count"), bot("count"), bot("count")}, Params: []string{"seed=42"}})
	if err != nil {
		t.Fatal(err)
	}
	// Player p sends p+1 ones per turn, three turns each.
	if want := "3\n6\n9\nseed=42\n"; out != want {
		t.Errorf("stdout %q, want %q", out, want)
	}
}

func TestTimeouts(t *testing.T) {
	start := time.Now()
	out, _, err := play(t, Config{Players: []string{bot("slow"), bot("exit"), bot("silent"), bot("count")}})
	if err != nil {
		t.Fatal(err)
	}
	if want := "-1\n-1\n-1\n12\n"; out != want {
		t.Errorf("stdout %q, want %q", out, want)
	}
	// slow and silent wait out the 300 ms limit once each; exit doesn't.
	if d := time.Since(start); d > 1500*time.Millisecond {
		t.Errorf("took %v", d)
	}
}

func TestMissingPlayerLoses(t *testing.T) {
	out, errOut, err := play(t, Config{Players: []string{bot("count"), "/nonexistent/bot --flag"}})
	if err != nil {
		t.Fatal(err)
	}
	if want := "3\n-1\n"; out != want {
		t.Errorf("stdout %q, want %q", out, want)
	}
	if !strings.Contains(errOut, "Player 2: cannot start") {
		t.Errorf("stderr %q", errOut)
	}
}

// TestExtraLinesWait checks that lines a bot prints beyond what was asked
// are kept for its next turn, as on CodinGame.
func TestExtraLinesWait(t *testing.T) {
	out, _, err := play(t, Config{Players: []string{bot("extra"), bot("count")}})
	if err != nil {
		t.Fatal(err)
	}
	// Player 0's extra line answers part of turn 2; its last line is left over.
	if want := "3\n6\n"; out != want {
		t.Errorf("stdout %q, want %q", out, want)
	}
}

func TestStderrIsPrefixed(t *testing.T) {
	_, errOut, err := play(t, Config{Players: []string{bot("count"), bot("stderr")}})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Player 2: thinking about turn 0\n", "Player 2: still thinking\n"} {
		if !strings.Contains(errOut, want) {
			t.Errorf("stderr lacks %q:\n%s", want, errOut)
		}
	}
	if strings.Contains(errOut, "Player 1:") {
		t.Errorf("player 1 wrote nothing:\n%s", errOut)
	}
}

func TestJSONLog(t *testing.T) {
	path := filepath.Join(t.TempDir(), "match_0.json")
	if _, _, err := play(t, Config{Players: []string{bot("count"), bot("silent")}, Params: []string{"seed=7"}, LogFile: path}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var log struct {
		Scores    map[string]int `json:"scores"`
		UInput    []string       `json:"uinput"`
		Tooltips  []Tooltip      `json:"tooltips"`
		Summaries []string       `json:"summaries"`
	}
	if err := json.Unmarshal(data, &log); err != nil {
		t.Fatal(err)
	}
	if log.Scores["0"] != 3 || log.Scores["1"] != -1 || len(log.Scores) != 2 {
		t.Errorf("scores %v", log.Scores)
	}
	if len(log.UInput) != 1 || log.UInput[0] != "seed=7" {
		t.Errorf("uinput %q", log.UInput)
	}
	if len(log.Tooltips) != 1 || log.Tooltips[0].Text != "$1: timeout!" || log.Tooltips[0].Player != 1 {
		t.Errorf("tooltips %+v", log.Tooltips)
	}
	if len(log.Summaries) < 3 || log.Summaries[0] != "turn 1: $0 plays" {
		t.Errorf("summaries %q", log.Summaries)
	}
}

func TestRefereeCrash(t *testing.T) {
	crash := func(in io.Reader, out io.Writer) error {
		bufio.NewReader(in).ReadString('\n')
		return fmt.Errorf("boom")
	}
	var o strings.Builder
	err := Main(crash, Config{Players: []string{bot("count"), bot("count")}}, &o, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "boom") || o.String() != "" {
		t.Errorf("err %v, stdout %q", err, o.String())
	}
}
