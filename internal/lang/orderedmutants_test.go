package lang

import (
	"slices"
	"testing"
)

// OrderedMutants orders by file, then line, then id, and leaves the slice it
// is given as it was (#1889).
func TestOrderedMutants(t *testing.T) {
	line := Mutant{File: "a.go", Line: 4, ID: "z"}
	id := Mutant{File: "a.go", Line: 9, ID: "x"}
	tie := Mutant{File: "a.go", Line: 9, ID: "y"}
	file := Mutant{File: "b.go", Line: 1, ID: "a"}
	given := []Mutant{file, tie, id, line}

	got := OrderedMutants(given)

	if want := []Mutant{line, id, tie, file}; !slices.Equal(got, want) {
		t.Errorf("ordered %v, want %v", got, want)
	}
	if !slices.Equal(given, []Mutant{file, tie, id, line}) {
		t.Errorf("the given slice is now %v, want it unchanged", given)
	}
}
