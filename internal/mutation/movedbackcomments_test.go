package mutation

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// mutago re-prints the mutated function without its comments, so a
// mutant's diff also removes comment lines next to the mutated statement
// (#1494). Go's Kept has no entry for a comment line, and the removed lines
// form two runs; each is placed by the kept lines around it and must read
// as old has it there.
func TestMovedBackComments(t *testing.T) {
	// old's line 2 was deleted since: each line below it moved up by one.
	old := "func f() {\n\tx := 1\n\t// c1\n\t// c2\n\tid := 2\n\tg()\n\t// c3\n}\n"
	kept := map[int]int{1: 1, 5: 4, 6: 5, 8: 7}
	for _, tc := range []struct {
		name string
		old  string
		m    lang.Mutant
		want lang.Mutant
		ok   bool
	}{
		{"comment lines around the mutated statement", old,
			lang.Mutant{Line: 5, Diff: "--- Original\n+++ New\n@@ -2,5 +2,5 @@\n-\t// c1\n-\t// c2\n+\n \tid := 2\n-\tg()\n-\t// c3\n+\t_ = 0\n+\n }\n"},
			lang.Mutant{Line: 6, Diff: "@@ -3 +3 @@\n-\t// c1\n-\t// c2\n+\n \tid := 2\n-\tg()\n-\t// c3\n+\t_ = 0\n+\n"}, true},
		{"a removed comment line reads otherwise there",
			"func f() {\n\tx := 1\n\t// c1\n\t// other\n\tid := 2\n\tg()\n\t// c3\n}\n",
			lang.Mutant{Line: 5, Diff: "@@ -2,5 +2,5 @@\n-\t// c1\n-\t// c2\n+\n \tid := 2\n-\tg()\n-\t// c3\n+\t_ = 0\n+\n"},
			lang.Mutant{}, false},
		{"a removed code line reads otherwise there",
			"func f() {\n\tx := 1\n\t// c1\n\t// c2\n\tid := 2\n\tg(1)\n\t// c3\n}\n",
			lang.Mutant{Line: 5, Diff: "@@ -2,5 +2,5 @@\n-\t// c1\n-\t// c2\n+\n \tid := 2\n-\tg()\n-\t// c3\n+\t_ = 0\n+\n"},
			lang.Mutant{}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := MovedBack(tc.m, tc.old, kept)

			if got != tc.want || ok != tc.ok {
				t.Errorf("got %+v, %v, want %+v, %v", got, ok, tc.want, tc.ok)
			}
		})
	}
}

// The kept lines of a mutant's diff place its other lines; they must all
// place them alike, and inside old.
func TestMovedBackPlaced(t *testing.T) {
	for _, tc := range []struct {
		name string
		old  string
		kept map[int]int
		m    lang.Mutant
		want lang.Mutant
		ok   bool
	}{
		{"a comment line at old's first line", "// c\na\nx\n", map[int]int{2: 2},
			lang.Mutant{Line: 2, Diff: "@@ -1,2 +1,2 @@\n-// c\n-a\n+\n"},
			lang.Mutant{Line: 2, Diff: "@@ -1 +1 @@\n-// c\n-a\n+\n"}, true},
		{"two kept lines place it apart", "b\nb\nb\n", map[int]int{1: 1, 3: 2},
			lang.Mutant{Line: 1, Diff: "@@ -1,2 +1 @@\n-b\n-b\n+c\n"}, lang.Mutant{}, false},
		{"placed before old's first line", "a\n", map[int]int{1: 2},
			lang.Mutant{Line: 2, Diff: "@@ -1,2 +1 @@\n-z\n-a\n+c\n"}, lang.Mutant{}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := MovedBack(tc.m, tc.old, tc.kept)

			if got != tc.want || ok != tc.ok {
				t.Errorf("got %+v, %v, want %+v, %v", got, ok, tc.want, tc.ok)
			}
		})
	}
}
