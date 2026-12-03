package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/rzabcio/adventofcode-2026/internal/core"
	"github.com/rzabcio/adventofcode-2026/internal/days"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr *os.File) error {
	if len(args) == 0 || args[0] == "help" {
		printUsage(stdout)
		return nil
	}

	if args[0] == "list" {
		for _, puzzle := range days.All() {
			fmt.Fprintf(stdout, "day %02d part %d\t%s\n", puzzle.Day, puzzle.Part, puzzle.Name)
		}
		return nil
	}

	day, part, suffix, inputPath, debug, err := parseRunArgs(args)
	if err != nil {
		return err
	}

	if day < 1 {
		return fmt.Errorf("invalid day %d", day)
	}
	if part < 1 {
		return fmt.Errorf("invalid part %d", part)
	}

	puzzle, ok := days.Lookup(day, part)
	if !ok {
		return fmt.Errorf("no solution registered for day %02d part %d", day, part)
	}

	logger, err := core.NewLogger("logs/aoc.log", debug, stderr)
	if err != nil {
		return err
	}
	defer logger.Close()

	logger.Info(fmt.Sprintf("Starting day %02d part %d with input %q", day, part, inputName(suffix)))
	start := time.Now()
	text, err := core.LoadInput(core.InputRequest{
		Day:          day,
		Suffix:       suffix,
		OverridePath: inputPath,
	})
	if err != nil {
		logger.Error(fmt.Sprintf("Could not load input: %v", err))
		return err
	}

	answer, err := puzzle.Solve(text, logger)
	if err != nil {
		logger.Error(fmt.Sprintf("Puzzle failed after %s: %v", time.Since(start), err))
		return fmt.Errorf("day %02d part %d: %w", day, part, err)
	}
	logger.Info(fmt.Sprintf("Puzzle completed in %s", time.Since(start)))
	fmt.Fprintln(stdout, answer)
	return nil
}

func inputName(suffix string) string {
	if suffix == "" {
		return "final"
	}
	return suffix
}

func parseRunArgs(args []string) (day, part int, suffix, inputPath string, debug bool, err error) {
	positionals := make([]string, 0, 2)

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--debug":
			debug = true
		case "--input":
			if i+1 >= len(args) {
				return 0, 0, "", "", false, errors.New("--input requires a suffix")
			}
			suffix = args[i+1]
			if err := core.ValidateSuffix(suffix); err != nil {
				return 0, 0, "", "", false, err
			}
			i++
		case "--input-path":
			if i+1 >= len(args) {
				return 0, 0, "", "", false, errors.New("--input-path requires a file path")
			}
			inputPath = args[i+1]
			i++
		default:
			if len(args[i]) > 0 && args[i][0] == '-' {
				return 0, 0, "", "", false, fmt.Errorf("unknown option %q", args[i])
			}
			positionals = append(positionals, args[i])
		}
	}

	if len(positionals) != 2 {
		return 0, 0, "", "", false, errors.New("usage: go run . <day> <part> [--input suffix] [--input-path path] [--debug]")
	}
	day, err = strconv.Atoi(positionals[0])
	if err != nil {
		return 0, 0, "", "", false, fmt.Errorf("invalid day %q", positionals[0])
	}
	part, err = strconv.Atoi(positionals[1])
	if err != nil {
		return 0, 0, "", "", false, fmt.Errorf("invalid part %q", positionals[1])
	}
	return day, part, suffix, inputPath, debug, nil
}

func printUsage(stdout *os.File) {
	fmt.Fprintln(stdout, `Advent of Code 2026

Usage:
  go run . list
  go run . <day> <part> [--input suffix] [--input-path path] [--debug]

Examples:
  go run . 1 1
  go run . 1 1 --input test
  go run . 1 1 --debug
  go run . 1 1 --input test2
  go run . 3 1 --input-path ./data/day03.txt`)
}
