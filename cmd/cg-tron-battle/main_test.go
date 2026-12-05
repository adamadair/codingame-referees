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
	for _, want := range []string{"Tron Battle", "cgarena -o -r cg-tron-battle", "-p3", "-timeout", "###Seed",
		"###End", "RefereeCollection", "X0 Y0", "rıght", "-l logfile", "cg-brutaltester.jar -o"} {
		if !strings.Contains(errOut.String(), want) {
			t.Errorf("help text lacks %q", want)
		}
	}
}

// TestBadSeedExitsWithError checks a bad seed: like the C# referee, which
// crashes on int.Parse, the referee stops without a ranking.
func TestBadSeedExitsWithError(t *testing.T) {
	in := "###Seed abc\n###Start 2\n"
	var out, errOut strings.Builder
	if code := cli.Run("cg-tron-battle", usage, tronbattle.Run, nil, strings.NewReader(in), &out, &errOut); code != 1 {
		t.Fatalf("exit %d, want 1", code)
	}
	if out.String() != "" || !strings.Contains(errOut.String(), "FormatException") {
		t.Errorf("stdout %q\nstderr %q", out.String(), errOut.String())
	}
}

// TestPlaysAGame plays a short game, as cgarena -o would send it, in which
// player 0 sends an unknown direction.
func TestPlaysAGame(t *testing.T) {
	in := "###Seed 42\n###Start 2\nNORTH\nup\n"
	var out, errOut strings.Builder
	if code := cli.Run("cg-tron-battle", usage, tronbattle.Run, nil, strings.NewReader(in), &out, &errOut); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	want := "###Input 0\n2 0\n20 2 20 2\n3 10 3 10\n###Output 0 1\n" +
		"###Input 1\n2 1\n-1 -1 -1 -1\n3 10 3 10\n###Output 1 1\n###End 1 0\n"
	if out.String() != want {
		t.Errorf("stdout %q\nwant   %q", out.String(), want)
	}
}
