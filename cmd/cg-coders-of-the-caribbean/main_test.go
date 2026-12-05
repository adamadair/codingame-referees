package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/adamadair/codingame-referees/internal/cli"
	"github.com/adamadair/codingame-referees/internal/games/caribbean"
)

func TestHelp(t *testing.T) {
	var out, errOut strings.Builder
	code := cli.Run("cg-coders-of-the-caribbean", usage, caribbean.Run, []string{"-h"}, strings.NewReader(""), &out, &errOut)
	if code != 0 {
		t.Errorf("exit %d, want 0", code)
	}
	for _, want := range []string{"Coders of the Caribbean", "league level 3", "shipsPerPlayer=<1-3>", "mineCount=<5-10>",
		"barrelCount=<10-26>", "seed=", "UINPUT", "Exit status", "-l logfile", "cg-brutaltester"} {
		if !strings.Contains(errOut.String(), want) {
			t.Errorf("help text lacks %q", want)
		}
	}
}

// TestCrashExitsWithError checks a one-player game: like Java, the
// referee fails while reporting the init error and prints no scores.
func TestCrashExitsWithError(t *testing.T) {
	in := "[[INIT] 2]\n1\nseed=1\n[[GET_GAME_INFO] 0]\n"
	var out, errOut strings.Builder
	if code := cli.Run("cg-coders-of-the-caribbean", usage, caribbean.Run, nil, strings.NewReader(in), &out, &errOut); code != 1 {
		t.Fatalf("exit %d, want 1", code)
	}
	if strings.Contains(out.String(), "[[SCORES]") || !strings.Contains(errOut.String(), "mines is null") {
		t.Errorf("stdout %q\nstderr %q", out.String(), errOut.String())
	}
}

// TestArenaMode plays one game the way cgarena runs the referee: a bot that
// echoes its input (and so sends invalid moves) against one that exits at
// once (and so times out).
func TestArenaMode(t *testing.T) {
	log := filepath.Join(t.TempDir(), "match_0.json")
	args := []string{"-p1", "cat", "-p2", "true", "-seed", "42", "-l", log}
	var out, errOut strings.Builder
	if code := cli.RunArena("cg-coders-of-the-caribbean", usage, caribbean.Run, cli.Arena{}, args, strings.NewReader(""), &out, &errOut); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	if len(lines) < 3 || !strings.Contains(out.String(), "\nseed=42\n") {
		t.Fatalf("stdout %q", out.String())
	}
	data, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	var game struct {
		Scores map[string]int `json:"scores"`
	}
	if err := json.Unmarshal(data, &game); err != nil {
		t.Fatal(err)
	}
	for i := range 2 {
		if want := lines[i]; want != fmt.Sprint(game.Scores[fmt.Sprint(i)]) || len(game.Scores) != 2 {
			t.Errorf("player %d: stdout score %s, JSON log scores %v", i, want, game.Scores)
		}
	}
}

func TestArenaModeArguments(t *testing.T) {
	for _, args := range [][]string{{"-p1", "cat"}, {"-p1", "cat", "-p2", "cat", "-seed", "x"}, {"-seed", "4"}} {
		var out, errOut strings.Builder
		if code := cli.RunArena("cg-coders-of-the-caribbean", usage, caribbean.Run, cli.Arena{}, args, strings.NewReader(""), &out, &errOut); code != 2 {
			t.Errorf("%q: exit %d, want 2", args, code)
		}
	}
}
