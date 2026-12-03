package days

import (
	"fmt"
	"io"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/rzabcio/adventofcode-2026/internal/core"
)

func TestRegisteredFinalAnswers(t *testing.T) {
	_, currentFile, _, _ := runtime.Caller(0)
	repositoryRoot := filepath.Join(filepath.Dir(currentFile), "../..")
	for _, puzzle := range All() {
		if !puzzle.HasExpected {
			continue
		}
		puzzle := puzzle
		t.Run(puzzle.Name, func(t *testing.T) {
			input, err := core.LoadInput(core.InputRequest{
				Day:          puzzle.Day,
				OverridePath: filepath.Join(repositoryRoot, "data", fmt.Sprintf("day%02d.txt", puzzle.Day)),
			})
			if err != nil {
				t.Fatal(err)
			}
			logger, err := core.NewLogger(t.TempDir()+"/test.log", false, io.Discard)
			if err != nil {
				t.Fatal(err)
			}
			defer logger.Close()

			got, err := puzzle.Solve(input, logger)
			if err != nil {
				t.Fatal(err)
			}
			if got != puzzle.Expected {
				t.Fatalf("answer = %d, want %d", got, puzzle.Expected)
			}
		})
	}
}
