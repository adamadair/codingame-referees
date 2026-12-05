// Package dotnet reproduces the .NET library behaviour that C# referees
// depend on, as mono runs it: System.Random with a seed, int.Parse and
// string.ToUpper in the en-US culture, string.Split() and
// Console.ReadLine's line ends.
//
// testdata/expected.txt is produced by testdata/Gen.cs with mono:
//
//	mcs -out:/tmp/Gen.exe testdata/Gen.cs && LANG=en_US.UTF-8 mono /tmp/Gen.exe testdata/inputs.txt > testdata/expected.txt
package dotnet

import (
	"bufio"
	"errors"
	"io"
	"strings"
	"unicode"
)

const (
	mbig  = int32(2147483647) // Int32.MaxValue
	mseed = int32(161803398)
)

// Random is System.Random created with a seed: Knuth's subtractive
// generator, as in the .NET Framework reference source (and .NET Core's
// seeded "Net5CompatSeedImpl").
type Random struct {
	inext, inextp int
	seedArray     [56]int32
}

// NewRandom is new Random(seed). The arithmetic wraps like C#'s
// unchecked int arithmetic.
func NewRandom(seed int32) *Random {
	r := &Random{}
	var subtraction int32
	if seed == -2147483648 {
		subtraction = mbig
	} else if seed < 0 {
		subtraction = -seed
	} else {
		subtraction = seed
	}
	mj := mseed - subtraction
	r.seedArray[55] = mj
	mk := int32(1)
	for i := 1; i < 55; i++ {
		ii := (21 * i) % 55
		r.seedArray[ii] = mk
		mk = mj - mk // may wrap, as in C#
		if mk < 0 {
			mk += mbig
		}
		mj = r.seedArray[ii]
	}
	for k := 1; k < 5; k++ {
		for i := 1; i < 56; i++ {
			r.seedArray[i] -= r.seedArray[1+(i+30)%55]
			if r.seedArray[i] < 0 {
				r.seedArray[i] += mbig
			}
		}
	}
	r.inext = 0
	r.inextp = 21
	return r
}

func (r *Random) internalSample() int32 {
	locINext, locINextp := r.inext+1, r.inextp+1
	if locINext >= 56 {
		locINext = 1
	}
	if locINextp >= 56 {
		locINextp = 1
	}
	retVal := r.seedArray[locINext] - r.seedArray[locINextp]
	if retVal == mbig {
		retVal--
	}
	if retVal < 0 {
		retVal += mbig
	}
	r.seedArray[locINext] = retVal
	r.inext, r.inextp = locINext, locINextp
	return retVal
}

func (r *Random) sample() float64 {
	return float64(r.internalSample()) * (1.0 / float64(mbig))
}

// Next is Random.Next(): a value in [0, Int32.MaxValue).
func (r *Random) Next() int32 { return r.internalSample() }

// NextN is Random.Next(maxValue): a value in [0, maxValue). It panics on a
// negative maxValue, as .NET throws ArgumentOutOfRangeException.
func (r *Random) NextN(maxValue int32) int32 {
	if maxValue < 0 {
		panic("System.ArgumentOutOfRangeException: 'maxValue' must be greater than zero.")
	}
	return int32(float64(r.sample() * float64(maxValue)))
}

// NextDouble is Random.NextDouble(): a value in [0, 1).
func (r *Random) NextDouble() float64 { return r.sample() }

// ErrFormat and ErrOverflow are the FormatException and OverflowException
// of int.Parse.
var (
	ErrFormat   = errors.New("System.FormatException: Input string was not in a correct format.")
	ErrOverflow = errors.New("System.OverflowException: Value was either too large or too small for an Int32.")
)

func isWhite(c byte) bool { return c == ' ' || (c >= '\t' && c <= '\r') }

// ParseInt is int.Parse(s) in the en-US culture (NumberStyles.Integer):
// optional leading and trailing white space (tab to carriage return and
// space), an optional + or - sign, and ASCII digits. Trailing NUL
// characters are ignored, as in .NET.
func ParseInt(s string) (int32, error) {
	i := 0
	for i < len(s) && isWhite(s[i]) {
		i++
	}
	neg := false
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		neg = s[i] == '-'
		i++
	}
	start := i
	var v int64
	overflow := false
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		v = v*10 + int64(s[i]-'0')
		if v > 1<<31 {
			overflow = true
			v = 1 << 31
		}
		i++
	}
	if i == start {
		return 0, ErrFormat
	}
	for i < len(s) && isWhite(s[i]) {
		i++
	}
	for i < len(s) && s[i] == 0 {
		i++
	}
	if i != len(s) {
		return 0, ErrFormat
	}
	if neg {
		v = -v
	}
	if overflow || v > 2147483647 || v < -2147483648 {
		return 0, ErrOverflow
	}
	return int32(v), nil
}

// ToUpper is string.ToUpper() in the en-US culture: a simple, one rune to
// one rune mapping, so ß stays ß, while ı becomes I and ſ becomes S.
func ToUpper(s string) string { return strings.ToUpper(s) }

// Split is string.Split() with no arguments: it splits on every white
// space character (char.IsWhiteSpace, which agrees with unicode.IsSpace)
// and keeps empty parts, so "a  b" gives "a", "", "b".
func Split(s string) []string {
	parts := []string{}
	start := 0
	for i, c := range s {
		if unicode.IsSpace(c) {
			parts = append(parts, s[start:i])
			start = i + len(string(c))
		}
	}
	return append(parts, s[start:])
}

// LineReader reads lines like Console.ReadLine (StreamReader.ReadLine): a
// line ends at "\n", "\r" or "\r\n".
type LineReader struct {
	r *bufio.Reader
}

// NewLineReader reads lines from r.
func NewLineReader(r io.Reader) *LineReader { return &LineReader{r: bufio.NewReader(r)} }

// ReadLine returns the next line. ok is false at the end of the input,
// where ReadLine returns null.
func (l *LineReader) ReadLine() (line string, ok bool, err error) {
	var b strings.Builder
	for {
		c, err := l.r.ReadByte()
		if err == io.EOF {
			return b.String(), b.Len() > 0, nil
		}
		if err != nil {
			return "", false, err
		}
		switch c {
		case '\n':
			return b.String(), true, nil
		case '\r':
			if next, err := l.r.Peek(1); err == nil && next[0] == '\n' {
				l.r.ReadByte()
			}
			return b.String(), true, nil
		}
		b.WriteByte(c)
	}
}
