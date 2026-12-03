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
internal/core/             Input, puzzle, and logging framework
internal/days/registry.go  Day/part registry
internal/days/dayXX/       Independent day solutions
data/dayXX.txt             Final input
data/dayXX.<suffix>.txt    Named input variant
logs/aoc.log               Application log
```

## Adding a new day

1. Create a package for the day:

   ```text
   internal/days/day04/day04.go
   ```

2. Implement both parts using the shared solver signature:

   ```go
   package day04

   import "github.com/rzabcio/adventofcode-2026/internal/core"

   func Part1(input string, logger *core.Logger) (int64, error) {
       // Solve part 1.
       return 0, nil
   }

   func Part2(input string, logger *core.Logger) (int64, error) {
       // Solve part 2.
       return 0, nil
   }
   ```

3. Register both parts in `internal/days/registry.go`:

   ```go
   import "github.com/rzabcio/adventofcode-2026/internal/days/day04"
   ```

   Then add:

   ```go
   {Day: 4, Part: 1, Name: "Day 04 / Part 1", Solve: day04.Part1},
   {Day: 4, Part: 2, Name: "Day 04 / Part 2", Solve: day04.Part2},
   ```

4. Add the corresponding inputs:

   ```text
   data/day04.txt
   data/day04.test.txt
   ```

5. Run and verify:

   ```bash
   gofmt -w internal/days/day04/day04.go internal/days/registry.go
   go test ./...
   go run . list
   go run . 4 1 --input test
   ```

Expected final answers are registered once beside their solver:

```go
const Part1Want int64 = 186276
```

Register that constant in `internal/days/registry.go` with `HasExpected: true`.
The shared `TestRegisteredFinalAnswers` test automatically loads the final
input, runs every registered answer, and compares the numeric result.
