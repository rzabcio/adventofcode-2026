package days

import "testing"

func TestAllRegistersBothPartsForFirstThreeDays(t *testing.T) {
	puzzles := All()
	if len(puzzles) < 6 {
		t.Fatalf("All() returned %d puzzles, want at least 6", len(puzzles))
	}
	for day := 1; day <= 3; day++ {
		for part := 1; part <= 2; part++ {
			if _, ok := Lookup(day, part); !ok {
				t.Fatalf("Lookup(%d, %d) did not find a registered puzzle", day, part)
			}
		}
	}
}
