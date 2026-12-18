package mutation

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A mutant of a file that lines were deleted from moves back to the file
// before (#1028) by its lines from its first change to its last: a
// context line outside them may have lost a neighbour there. The lines it
// removes, with the context lines between them, must be there as they
// are, one after the other.
func TestMovedBack(t *testing.T) {
	for _, tc := range []struct {
		name string
		old  string
		kept map[int]int
		m    lang.Mutant
		want lang.Mutant
		ok   bool
	}{
		{"a line deleted above", "a\nx\nb\n", map[int]int{1: 1, 3: 2},
			lang.Mutant{File: "f", Line: 2, Mutator: "m", Diff: "@@ -2 +2 @@\n-b\n+:\n", ID: "i"},
			lang.Mutant{File: "f", Line: 3, Mutator: "m", Diff: "@@ -3 +3 @@\n-b\n+:\n", ID: "i"}, true},
		{"a context line was deleted", "a\nx\nb\nc\n", map[int]int{1: 1, 3: 2, 4: 3},
			lang.Mutant{Line: 2, Diff: "--- Original\n+++ New\n@@ -1,3 +1,3 @@\n a\n-b\n+B\n c\n"},
			lang.Mutant{Line: 3, Diff: "@@ -3 +3 @@\n-b\n+B\n"}, true},
		{"two removed lines", "x\ny\na\nb\n", map[int]int{1: 1, 3: 2, 4: 3},
			lang.Mutant{Line: 2, Diff: "@@ -2,2 +2 @@\n-a\n-b\n+c\n"},
			lang.Mutant{Line: 3, Diff: "@@ -3 +3 @@\n-a\n-b\n+c\n"}, true},
		{"the removed line differs there", "a\n  b\n", map[int]int{1: 1, 2: 2},
			lang.Mutant{Line: 2, Diff: "@@ -2 +2 @@\n-b\n+:\n"}, lang.Mutant{}, false},
		{"a line deleted between the removed lines", "a\nx\nb\n", map[int]int{1: 1, 3: 2},
			lang.Mutant{Line: 1, Diff: "@@ -1,2 +1 @@\n-a\n-b\n+c\n"}, lang.Mutant{}, false},
		{"a removed line not kept", "a\nb\n", map[int]int{1: 1},
			lang.Mutant{Line: 2, Diff: "@@ -2 +2 @@\n-b\n+:\n"}, lang.Mutant{}, false},
		{"nothing removed", "a\n", map[int]int{1: 1},
			lang.Mutant{Line: 1, Diff: "@@ -1,0 +2 @@\n+x\n"}, lang.Mutant{}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := MovedBack(tc.m, tc.old, tc.kept)

			if got != tc.want || ok != tc.ok {
				t.Errorf("got %+v, %v, want %+v, %v", got, ok, tc.want, tc.ok)
			}
		})
	}
}
