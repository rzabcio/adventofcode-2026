package days

import (
	"sort"

	"github.com/rzabcio/adventofcode-2026/internal/core"
	"github.com/rzabcio/adventofcode-2026/internal/days/day01"
)

func All() []core.Puzzle {
	puzzles := []core.Puzzle{
		{Day: 1, Part: 1, Name: "Day 01 / Part 1", Solve: day01.Part1, Expected: day01.Part1Want, HasExpected: true},
		{Day: 1, Part: 2, Name: "Day 01 / Part 2", Solve: day01.Part2, Expected: day01.Part2Want, HasExpected: true},
	}
	sort.Slice(puzzles, func(i, j int) bool {
		if puzzles[i].Day == puzzles[j].Day {
			return puzzles[i].Part < puzzles[j].Part
		}
		return puzzles[i].Day < puzzles[j].Day
	})
	return puzzles
}

func Lookup(day, part int) (core.Puzzle, bool) {
	for _, puzzle := range All() {
		if puzzle.Day == day && puzzle.Part == part {
			return puzzle, true
		}
	}
	return core.Puzzle{}, false
}
