# Advent of Code 2026

A small Go CLI for solving Advent of Code 2026 puzzles. Each day and part has
its own package, while the CLI, input loading, and logging live in shared code.

## Requirements

- Go 1.27 or newer

## Usage

List registered puzzles:

```bash
go run . list
```

Run a part using your final input:

```bash
go run . 1 1
```

By default, day 1 part 1 reads `data/day01.txt`.

Run a part using a named input variant:

```bash
go run . 1 1 --input test
go run . 1 1 --input test2
```

These read `data/day01.test.txt` and `data/day01.test2.txt`, respectively.
The suffix may contain letters, numbers, `-`, and `_`.

Read from an explicitly specified file:

```bash
go run . 1 1 --input-path ./path/to/input.txt
```

The same project tasks are available through `make`:

```bash
make next-day
make fmt
make test
make lint-check
make check
make clean
```

`make next-day` scaffolds the next day package, registers both parts with
placeholder wanted values, and creates its final and test input files. Replace
the generated `Part1Want` and `Part2Want` values before implementing the
solutions.

`core.LoadInput` returns the raw input as `[]byte`. Common formats can be parsed
with `core.ParseInts` for a flat `[]int` or `core.ParseIntLines` for a
line-based `[][]int`.

Show logs in the console:

```bash
go run . 1 1 --debug
```

Logs are always written to `logs/aoc.log`. The file contains timestamps and
levels; console output contains only the message text. Without `--debug`, only
`INFO` messages are shown in the console. With `--debug`, all log levels are
shown. Log files rotate after 10 MB, keeping three compressed backups for up to
30 days.

## Project layout

```text
main.go                   CLI entrypoint
internal/core/            Input, puzzle, and logging framework
internal/days/registry.go  Day/part registry
internal/days/dayXX/       Independent day solutions
data/dayXX.txt             Final input
data/dayXX.<suffix>.txt    Named input variant
logs/aoc.log               Application log
```

## Adding a new day

### Automatic (recommended)

```bash
make next-day
```

This finds the next missing `dayXX` directory and creates:

```text
internal/days/dayXX/dayXX.go
data/dayXX.txt
data/dayXX.test.txt
```

It also adds both solver registrations to `internal/days/registry.go`, including
`Part1Want`, `Part2Want`, and `HasExpected: true`.

Replace the generated wanted values, then implement both parts using the shared
solver signature.

### Manual

1. Create the package:

   ```text
   internal/days/day04/day04.go
   ```

2. Add the package comment, wanted values, and both solver functions:

   ```go
   // Package day04 solves Advent of Code 2026 Day 04.
   package day04

   import "github.com/rzabcio/adventofcode-2026/internal/core"

   const (
       Part1Want int64 = 123
       Part2Want int64 = 456
   )

   func Part1(input []byte, logger *core.Logger) (int64, error) {
       // Solve part 1.
       return 0, nil
   }

   func Part2(input []byte, logger *core.Logger) (int64, error) {
       // Solve part 2.
       return 0, nil
   }
   ```

3. Import the package in `internal/days/registry.go`:

   ```go
   import "github.com/rzabcio/adventofcode-2026/internal/days/day04"
   ```

4. Register both parts with their wanted values:

   ```go
   { Day: 4, Part: 1, Name: "Day 04 / Part 1", Solve: day04.Part1, Expected: day04.Part1Want, HasExpected: true, },
   { Day: 4, Part: 2, Name: "Day 04 / Part 2", Solve: day04.Part2, Expected: day04.Part2Want, HasExpected: true, },
   ```

5. Add the inputs (there could be more tests, but this one is required):

   ```text
   data/day04.txt
   data/day04.test.txt
   ```

6. Format and verify:

   ```bash
   make fmt
   make test
   make check
   go run . list
   go run . 4 1 --input test
   ```

The shared `TestRegisteredFinalAnswers` test automatically loads the final
input for every registry entry with `HasExpected: true`, runs the solver, and
compares its numeric result with the registered wanted value.
