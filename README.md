# codingame-referees

Go ports of the official CodinGame Java referees. Given the same seed and
the same bot outputs, a ported referee plays the same game as the Java
original. Where CodinGame never published a referee (Tron Battle), the
port follows a C# referee from eulerscheZahl's RefereeCollection instead. The players get the same input, and the game ends with the same
outcome and scores. Lines that only feed the viewer don't need to match.

## Commands

These referees are made to be run by
[cgarena](https://github.com/adamadair/cgarena), which plays many games
between bots and reports win rates.

The Java ports work with cgarena's default mode. Given `-p1` and `-p2`,
they start the bots themselves and play one game, like CodinGame's SDK
referees. They print each player's score on its own line, then the UINPUT
lines (`seed=...`), and with `-l` they write the JSON log that cgarena
checks:

```bash
cgarena -r cg-hypersonic -p1 "python3 bot1.py" -p2 ./bot2 -n 100 -t 4 -s -l logs
```

Without `-p1`, they speak CodinGame's legacy runner protocol (`[[INIT]]`,
`[[GET_GAME_INFO]]`, ...) on stdin and stdout, which cg-brutaltester's
default mode drives.

`cg-tron-battle` speaks the RefereeCollection's `###` protocol instead, like
the C# referee it ports, so cgarena and cg-brutaltester run it in their old
mode (`-o`):

```bash
cgarena -o -r cg-tron-battle -p1 ./bot1 -p2 ./bot2 -n 100 -s
```

| Command | Game |
|---|---|
| `cg-game-of-drones` | Game of Drones |
| `cg-coders-of-the-caribbean` | Coders of the Caribbean (league level 3) |
| `cg-hypersonic` | Hypersonic (game versions 1-4) |
| `cg-code-busters` | Code Busters (multiplayer puzzle, final league) |
| `cg-tron-battle` | Tron Battle (from the RefereeCollection C# referee; an old `###` referee for `cgarena -o`) |

```bash
go install github.com/adamadair/codingame-referees/cmd/cg-game-of-drones@latest
```

```bash
go install github.com/adamadair/codingame-referees/cmd/cg-coders-of-the-caribbean@latest
```

```bash
go install github.com/adamadair/codingame-referees/cmd/cg-hypersonic@latest
```

```bash
go install github.com/adamadair/codingame-referees/cmd/cg-code-busters@latest
```

```bash
go install github.com/adamadair/codingame-referees/cmd/cg-tron-battle@latest
```

Every command has `-h` for its parameters and usage.

`-l <file>` appends errors to a log file as well as stderr. In cgarena
mode (with `-p1`), it is the game's JSON log instead. By default no log
file is written.

## Layout

| Package | Purpose |
|---|---|
| `cmd/cg-*` | One command per ported referee |
| `internal/cli` | Shared command behaviour: `-l`, `-h`, exit codes, and the cgarena mode's `-p1`..`-p4` and `-seed` |
| `internal/arena` | The cgarena mode: starts the bots, drives a runner-protocol referee with CodinGame's time limits, prints the scores and writes the JSON log |
| `internal/games/*` | The ported game referees |
| `internal/cgref` | Port of the framework embedded in the Java referees (`AbstractReferee`, `MultiReferee`) and its stdin/stdout protocol |
| `internal/harness` | Plays the game runner's side of the protocol against a Java or Go referee (or a RefereeCollection C# referee's `###` protocol), records the game and compares two games |
| `internal/jrandom` | `java.util.Random`, bit for bit |
| `internal/jcollections` | Java `HashSet` iteration order |
| `internal/jregex` | Writing Go patterns that match exactly what Java patterns match |
| `internal/jmath` | Java's `Math.atan2` (fdlibm), `Math.round` and `(int)`/`(long)` casts |
| `internal/jprops` | `java.util.Properties.load` parsing rules |
| `internal/jscanner` | `java.util.Scanner`'s `nextLine` and `nextInt`, used to read runner commands |
| `internal/jstrings` | Java `String.split`, `parseInt`/`parseLong` (with Java's error messages), and UTF-16 `length()`/`substring()` |
| `internal/dotnet` | .NET's seeded `System.Random`, `int.Parse`, en-US `ToUpper`, `Split()` and `Console.ReadLine` line ends, as mono runs them |

## Tests

```bash
go test ./...
```

The comparison tests need `java` and `javac` (JDK 21 is known to work) and
the Java referee sources. They look for the sources in `../cg-java-referees`
next to this repository, or in `$CG_JAVA_REFEREES`. Without them those tests
are skipped.

The Tron Battle comparison tests need `mono` and `mcs`, and the C# sources
of eulerscheZahl's RefereeCollection in `../RefereeCollection` or
`$CG_REFEREE_COLLECTION`. Without them those tests are skipped. mono runs
with `LANG=en_US.UTF-8`, since the C# referee's results depend on the
culture.

`internal/cgref` is checked with a small toy game written twice: in
`testdata/ToyGame.java`, appended at test time to a framework copy taken
from an official referee, and in Go. Every scenario must produce the same
game on both. No CodinGame code is copied into this repository.

## Porting a referee

1. Implement `cgref.Game` and embed `cgref.Base` for the Java defaults.
2. Pick `cgref.Options` to match the referee's copy of the framework. The
   copies differ:

   | Referee | `UpdateScoresEachRound` | `InputsOnDemand` |
   |---|---|---|
   | Coders of the Caribbean | | |
   | Code Busters, Fantastic Bits, Hyper Sonic, SmashTheCode | ✓ | |
   | Coders Strike Back, Back to the Code | ✓ | ✓ |
   | Platinum Rift 1/2, Poker Chip Race, The Great Escape | to check | ✓ |

   Implement `cgref.GameOverChecker` if the referee overrides `gameOver()`
   and its framework calls it (Code Busters, Hyper Sonic).
3. Compare the port with the Java referee using `harness.RunCommand` and
   `harness.RunFunc` with deterministic bots, then `harness.Compare`.

Not yet supported: `SoloReferee`, the oldest framework copies' method
signatures (Platinum Rift, Poker Chip Race, The Great Escape), and the
hand-written protocol code in onboarding.

Referees with their own protocol code, like Game of Drones, are ported
without `cgref`: see `internal/games/gameofdrones`. Its tests also show how
to redirect a hard-coded Java log path at test time.

### Java traps found so far

- **Field initializers never run during the game.** `AbstractReferee`'s
  constructor runs the entire game, before the `Referee` subclass's field
  initializers execute. A field declared `int x = -1;` is `0` for the
  whole game, and an object field declared with `= new ...` is `null`
  unless `initReferee` assigns it. Port the zero value, not the
  initializer.
- `Math.round` rounds halves up (`round(-2.5) == -2`); Go's `math.Round`
  doesn't.
- Java `int` is 32 bits, and shift counts are masked to 5 bits. Use `int32`
  where overflow or shifts can happen.
- `Collections.sort` is stable. Use `slices.SortStableFunc`.
- Iterating a `HashMap` or `HashSet` follows Java's bucket order. It
  matters in Platinum Rift, and in Hypersonic, where it decides the order
  of items in the players' input: use `jcollections.HashSet`. That order
  depends on history, because `clear()` keeps the grown table. It isn't
  reproducible at all for keys without `hashCode()` (Poker Chip Race, Code
  Busters, Hypersonic's bombs): use a fixed order and document it.
- A Java assignment like `x = Integer.valueOf(...)` leaves `x` unchanged
  when parsing throws. Go's `x, err = ...` overwrites it, so assign only
  on success. The init-error frame can show the old value.
- `OutputData.toString()` trims its text, so trailing spaces on a block's
  last line are lost. `cgref` does the same.
- `Integer.parseInt` accepts any Unicode decimal digit in the Basic
  Multilingual Plane (`"١٢٣"` is 123), so use `jstrings.ParseInt`, not
  `strconv.Atoi`, wherever Java parses player output or parameters.
- `String.split` drops trailing empty strings. Use `jstrings.Split`.
- Go may fuse `a*b + c` into one FMA instruction on some CPUs, which Java
  never does. Wrap products in `float64(...)` where the result matters.
- `Math.atan2` is fdlibm, and Go's `math.Atan2` differs in the last bit
  on about 14% of Coders of the Caribbean's hex-grid angles. Use
  `jmath.Atan2` wherever Java's trigonometry feeds game logic.
- Static counters such as `Entity.UNIQUE_ENTITY_ID` advance on every
  constructor call, including objects that are thrown away. When IDs
  reach the players, take them at exactly the same points as Java.
- Java's `CASE_INSENSITIVE` folds ASCII only and its `\s` includes `\x0B`.
  Go's `(?i)` also folds `ſ` and the Kelvin sign, and its `\s` lacks
  `\x0B`. Spell keywords as `[Mm][Oo][Vv][Ee]` and whitespace as
  `[ \t\n\x0B\f\r]`, and anchor with `^...$` for `matches()`.
- Java fields that are `null` until init sets them can make the
  framework's init-error frame throw, so the referee stops without
  scores. Mirror that rather than drawing the frame from empty lists.
- Quirks to keep, not fix: Code Busters calls `snapToGameZone(position)`
  at spawn and discards the result, so busters can start off the map. It
  sizes its score arrays for 2 players while accepting 4, so a 3- or
  4-player game where all but one player dies crashes. Its `map`
  parameter's parse loop always throws.
- Copy message strings byte for byte: Code Busters' invalid-input text has
  a non-breaking space before `RELEASE`.
- C# referees (RefereeCollection) have their own traps:
  - Keep their `###` protocol: it is what `cgarena -o` and
    `cg-brutaltester -o` speak. One process can play several games, and
    the static `Random` carries over between them.
  - `new Random(seed)` is Knuth's subtractive generator, and its setup
    relies on wrapping `int` arithmetic. Use `internal/dotnet`, not
    `jrandom`.
  - `ToUpper()` and `int.Parse` use the current culture, so the referee's
    results depend on `LANG`: under en-US `"rıght"` (dotless i) is
    `RIGHT`, under `C.UTF-8` it is not, and Turkish rules would reject
    `"right"`. The port follows en-US.
  - `int.Parse` accepts surrounding white space and trailing NUL
    characters.
  - `Split(...)[0]` on a blank line throws, and the referee crashes.

# List of Referees to Port
1. Ghost in the cell
2. Coders of the Caribbean (ported: `cg-coders-of-the-caribbean`)
3. Code 4 life
4. Wondev Woman
5. Mean Max
6. Coders strike back
7. Back to the Code
8. Codebusters (ported: `cg-code-busters`)
9. Game of Drones (ported: `cg-game-of-drones`)
10. Hypersonic (ported: `cg-hypersonic`)
11. Smash the Code
12. The Great Escape
13. Tron (ported from the RefereeCollection C# referee: `cg-tron-battle`)
