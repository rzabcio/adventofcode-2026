package core

type Solver func(input []byte) (int64, error)

type Puzzle struct {
	Day      int
	Part     int
	Name     string
	Solve    Solver
	Expected *int64
}
