package days

import "testing"

func TestAllRegistersPuzzles(t *testing.T) {
	puzzles := All()
	if len(puzzles) == 0 {
		t.Fatal("All() returned no puzzles")
	}
	for _, puzzle := range puzzles {
		registered, ok := Lookup(puzzle.Day, puzzle.Part)
		if !ok {
			t.Fatalf("Lookup(%d, %d) did not find a registered puzzle", puzzle.Day, puzzle.Part)
		}
		if registered.Solve == nil {
			t.Fatalf("day %02d part %d has no solver", puzzle.Day, puzzle.Part)
		}
	}
}
