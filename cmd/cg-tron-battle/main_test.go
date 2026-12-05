package main

import (
	"strings"
	"testing"

	"github.com/adamadair/codingame-referees/internal/cli"
	"github.com/adamadair/codingame-referees/internal/games/tronbattle"
)

func TestHelp(t *testing.T) {
	var out, errOut strings.Builder
	code := cli.Run("cg-tron-battle", usage, tronbattle.Run, []string{"-h"}, strings.NewReader(""), &out, &errOut)
	if code != 0 {
		t.Errorf("exit %d, want 0", code)
	}
	for _, want := range []string{"Tron Battle", "RefereeCollection", "seed=<int>", "X0 Y0", "rıght",
		"UINPUT", "Timeouts", "-l logfile", "cg-brutaltester"} {
		if !strings.Contains(errOut.String(), want) {
			t.Errorf("help text lacks %q", want)
		}
	}
}

// TestBadSeedExitsWithError checks a bad seed: like the C# referee, which
// crashes on int.Parse, the referee stops without scores.
func TestBadSeedExitsWithError(t *testing.T) {
	in := "[[INIT] 2]\n2\nseed=abc\n[[GET_GAME_INFO] 0]\n"
	var out, errOut strings.Builder
	if code := cli.Run("cg-tron-battle", usage, tronbattle.Run, nil, strings.NewReader(in), &out, &errOut); code != 1 {
		t.Fatalf("exit %d, want 1", code)
	}
	if strings.Contains(out.String(), "[[SCORES]") || !strings.Contains(errOut.String(), "FormatException") {
		t.Errorf("stdout %q\nstderr %q", out.String(), errOut.String())
	}
}

// TestPlaysAGame plays a short game in which player 0 sends an unknown
// direction, and checks the ranking and UINPUT.
func TestPlaysAGame(t *testing.T) {
	in := "[[INIT] 2]\n2\nseed=42\n[[GET_GAME_INFO] 0]\n[[SET_PLAYER_OUTPUT] 1]\nNORTH\n" +
		"[[GET_GAME_INFO] 0]\n[[SET_PLAYER_OUTPUT] 1]\nup\n[[GET_GAME_INFO] 0]\n"
	var out, errOut strings.Builder
	if code := cli.Run("cg-tron-battle", usage, tronbattle.Run, nil, strings.NewReader(in), &out, &errOut); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	if !strings.HasSuffix(out.String(), "[[UINPUT] 1]\nseed=42\n[[SCORES] 2]\n0 0\n1 1\n") {
		t.Errorf("stdout %q", out.String())
	}
}
