package aoc

type Solver func(input string, logger *Logger) (string, error)

type Puzzle struct {
	Day   int
	Part  int
	Name  string
	Solve Solver
}
