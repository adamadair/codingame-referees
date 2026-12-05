package dotnet

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"math"
	"os"
	"strings"
	"testing"
)

func readLines(t *testing.T, path string) []string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var lines []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	return lines
}

// TestMatchesMono checks every line of testdata/expected.txt, which mono
// produced from testdata/Gen.cs.
func TestMatchesMono(t *testing.T) {
	expected := readLines(t, "testdata/expected.txt")
	inputs := readLines(t, "testdata/inputs.txt")

	var got []string
	for _, s := range []int32{0, 1, 42, 1000, 161803398, 161803399, 2147483647, 123456789, 987654321, 2} {
		r := NewRandom(s)
		got = append(got, fmt.Sprintf("seed %d", s))
		line := "next"
		for range 5 {
			line += fmt.Sprintf(" %d", r.Next())
		}
		got = append(got, line)
		line = "nextn"
		for range 10 {
			line += fmt.Sprintf(" %d %d", r.NextN(30), r.NextN(20))
		}
		line += fmt.Sprintf(" %d %d", r.NextN(1), r.NextN(0))
		got = append(got, line)
		line = "double"
		for range 3 {
			line += fmt.Sprintf(" %016x", math.Float64bits(r.NextDouble()))
		}
		got = append(got, line)
	}
	for i, h := range inputs {
		b, err := hex.DecodeString(strings.TrimSpace(h))
		if err != nil {
			t.Fatal(err)
		}
		in := string(b)
		got = append(got, fmt.Sprintf("case %d", i))
		if v, err := ParseInt(in); err != nil {
			got = append(got, "int error")
		} else {
			got = append(got, fmt.Sprintf("int %d", v))
		}
		got = append(got, "upper x"+hex.EncodeToString([]byte(ToUpper(in))))
		parts := Split(in)
		line := fmt.Sprintf("split %d", len(parts))
		for _, p := range parts {
			line += " x" + hex.EncodeToString([]byte(p))
		}
		got = append(got, line)
	}

	if len(got) != len(expected) {
		t.Fatalf("%d lines, expected %d", len(got), len(expected))
	}
	for i := range got {
		if got[i] != expected[i] {
			t.Errorf("line %d: got %q, want %q", i+1, got[i], expected[i])
		}
	}
}

func TestParseIntErrors(t *testing.T) {
	if _, err := ParseInt("2147483648"); err != ErrOverflow {
		t.Errorf("overflow: %v", err)
	}
	if _, err := ParseInt("abc"); err != ErrFormat {
		t.Errorf("format: %v", err)
	}
}

func TestLineReader(t *testing.T) {
	r := NewLineReader(strings.NewReader("a\nb\r\nc\rd\n\ne"))
	var got []string
	for {
		l, ok, err := r.ReadLine()
		if err != nil {
			t.Fatal(err)
		}
		if !ok {
			break
		}
		got = append(got, l)
	}
	if want := []string{"a", "b", "c", "d", "", "e"}; strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("got %q, want %q", got, want)
	}
}
