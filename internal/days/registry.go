package days

import (
	"sort"

	"github.com/rzabcio/adventofcode-2026/internal/aoc"
	"github.com/rzabcio/adventofcode-2026/internal/days/day01"
	"github.com/rzabcio/adventofcode-2026/internal/days/day02"
	"github.com/rzabcio/adventofcode-2026/internal/days/day03"
)

func All() []aoc.Puzzle {
	puzzles := []aoc.Puzzle{
		{Day: 1, Part: 1, Name: "Day 01 / Part 1", Solve: day01.Part1, Expected: day01.Part1Want, HasExpected: true},
		{Day: 1, Part: 2, Name: "Day 01 / Part 2", Solve: day01.Part2},
		{Day: 2, Part: 1, Name: "Day 02 / Part 1", Solve: day02.Part1},
		{Day: 2, Part: 2, Name: "Day 02 / Part 2", Solve: day02.Part2},
		{Day: 3, Part: 1, Name: "Day 03 / Part 1", Solve: day03.Part1},
		{Day: 3, Part: 2, Name: "Day 03 / Part 2", Solve: day03.Part2},
	}
	sort.Slice(puzzles, func(i, j int) bool {
		if puzzles[i].Day == puzzles[j].Day {
			return puzzles[i].Part < puzzles[j].Part
		}
		return puzzles[i].Day < puzzles[j].Day
	})
	return puzzles
}

func Lookup(day, part int) (aoc.Puzzle, bool) {
	for _, puzzle := range All() {
		if puzzle.Day == day && puzzle.Part == part {
			return puzzle, true
		}
	}
	return aoc.Puzzle{}, false
}
