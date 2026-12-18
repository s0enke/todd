package mutation

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A mutant of a file unchanged since the last green needs no move: Back
// returns it as it is (#1199), even when its diff also drops comment lines
// Kept has no line for, as mutago's re-printed statement/remove does. A
// changed file's mutant moves back as MovedBack moves it.
func TestBack(t *testing.T) {
	commented := "f()\n\t// c1\n\tx()\n\t// c2\n"
	nextToComments := lang.Mutant{File: "f", Line: 3, Mutator: "statement/remove", ID: "i",
		Diff: "--- Original\n+++ New\n@@ -1,4 +1,4 @@\n f()\n-\t// c1\n+\n-\tx()\n-\t// c2\n+\t_ = x\n+\n"}
	for _, tc := range []struct {
		name     string
		old, now string
		kept     map[int]int
		m        lang.Mutant
		want     lang.Mutant
		ok       bool
	}{
		{"a file kept whole", commented, commented, map[int]int{1: 1, 3: 3}, nextToComments, nextToComments, true},
		{"a line deleted above", "a\nx\nb\n", "a\nb\n", map[int]int{1: 1, 3: 2},
			lang.Mutant{File: "f", Line: 2, Mutator: "m", Diff: "@@ -2 +2 @@\n-b\n+:\n", ID: "i"},
			lang.Mutant{File: "f", Line: 3, Mutator: "m", Diff: "@@ -3 +3 @@\n-b\n+:\n", ID: "i"}, true},
		{"a changed file's mutant next to comments", commented + "y()\n", commented, map[int]int{1: 1, 3: 3}, nextToComments,
			lang.Mutant{File: "f", Line: 3, Mutator: "statement/remove", ID: "i", Diff: "@@ -2 +2 @@\n-\t// c1\n+\n-\tx()\n-\t// c2\n+\t_ = x\n+\n"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := Back(tc.m, []byte(tc.old), []byte(tc.now), tc.kept)

			if got != tc.want || ok != tc.ok {
				t.Errorf("got %+v, %v, want %+v, %v", got, ok, tc.want, tc.ok)
			}
		})
	}
}
