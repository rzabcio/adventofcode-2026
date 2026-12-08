package core

type Solver func(input []byte, logger *Logger) (int64, error)

type Puzzle struct {
	Day         int
	Part        int
	Name        string
	Solve       Solver
	Expected    int64
	HasExpected bool
}
