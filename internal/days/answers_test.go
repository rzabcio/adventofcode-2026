package days

import (
	"fmt"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/rzabcio/adventofcode-2026/internal/core"
)

func TestRegisteredFinalAnswers(t *testing.T) {
	_, currentFile, _, _ := runtime.Caller(0)
	repositoryRoot := filepath.Join(filepath.Dir(currentFile), "../..")
	for _, puzzle := range All() {
		if puzzle.Expected == nil {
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
			got, err := puzzle.Solve(input)
			if err != nil {
				t.Fatal(err)
			}
			if got != *puzzle.Expected {
				t.Fatalf("answer = %d, want %d", got, *puzzle.Expected)
			}
		})
	}
}
