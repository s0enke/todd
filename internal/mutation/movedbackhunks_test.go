package mutation

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
)

// mutago's diff has a hunk per change more than 6 lines apart, such as a
// trailing comment it drops far from the mutated statement (#1502). Each
// hunk moves back on its own, placed by its own kept lines, and the lines
// between the hunks stay as old has them.
func TestMovedBackHunks(t *testing.T) {
	m := lang.Mutant{Line: 11, Diff: "--- Original\n+++ New\n" +
		"@@ -1,5 +1,5 @@\n func f() {\n-\ta := 0 // c\n+\ta := 0\n \tb := 1\n \tb++\n \tb++\n" +
		"@@ -8,5 +8,5 @@\n \tb++\n \tb++\n \tb++\n-\tg()\n+\t_ = g\n }\n"}
	body := "\tb := 1\n\tb++\n\tb++\n\tb++\n\tb++\n\tb++\n\tb++\n\tb++\n"
	for _, tc := range []struct {
		name string
		old  string
		kept map[int]int
		want lang.Mutant
		ok   bool
	}{
		{"a line deleted above both hunks",
			"func f() {\n\tx := 9\n\ta := 0 // c\n" + body + "\tg()\n}\n",
			map[int]int{1: 1, 3: 2, 4: 3, 5: 4, 6: 5, 7: 6, 8: 7, 9: 8, 10: 9, 11: 10, 12: 11, 13: 12},
			lang.Mutant{Line: 12, Diff: "@@ -3 +3 @@\n-\ta := 0 // c\n+\ta := 0\n@@ -12 +12 @@\n-\tg()\n+\t_ = g\n"}, true},
		{"a line deleted between the hunks",
			"func f() {\n\ta := 0 // c\n\tx := 9\n" + body + "\tg()\n}\n",
			map[int]int{1: 1, 2: 2, 4: 3, 5: 4, 6: 5, 7: 6, 8: 7, 9: 8, 10: 9, 11: 10, 12: 11, 13: 12},
			lang.Mutant{Line: 12, Diff: "@@ -2 +2 @@\n-\ta := 0 // c\n+\ta := 0\n@@ -12 +12 @@\n-\tg()\n+\t_ = g\n"}, true},
		{"the first hunk's line reads otherwise there",
			"func f() {\n\tx := 9\n\ta := 0 // other\n" + body + "\tg()\n}\n",
			map[int]int{1: 1, 3: 2, 4: 3, 5: 4, 6: 5, 7: 6, 8: 7, 9: 8, 10: 9, 11: 10, 12: 11, 13: 12},
			lang.Mutant{}, false},
		{"the first hunk has no kept line",
			"func f() {\n\tx := 9\n\ta := 0 // c\n" + body + "\tg()\n}\n",
			map[int]int{1: 1, 4: 3, 5: 4, 6: 5, 7: 6, 8: 7, 9: 8, 10: 9, 11: 10, 12: 11, 13: 12},
			lang.Mutant{}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := MovedBack(m, tc.old, tc.kept)

			if got != tc.want || ok != tc.ok {
				t.Fatalf("got %+v, %v, want %+v, %v", got, ok, tc.want, tc.ok)
			}
			if !ok {
				return
			}
			mutated, err := judge.ApplyDiff(tc.old, got.Diff)
			if err != nil {
				t.Fatal(err)
			}
			want := strings.NewReplacer("\ta := 0 // c\n", "\ta := 0\n", "\tg()\n", "\t_ = g\n").Replace(tc.old)
			if mutated != want {
				t.Errorf("applied to old: got %q, want %q", mutated, want)
			}
		})
	}
}

// A hunk's new line counts the lines the hunks before it add and remove.
func TestMovedBackHunksShift(t *testing.T) {
	old := "func f() {\n\tx := 9\n\t// c\n\ta := 0\n\tb := 1\n\tb++\n\tb++\n\tb++\n\tb++\n\tb++\n\tb++\n\tb++\n\tg()\n}\n"
	kept := map[int]int{1: 1, 4: 3, 5: 4, 6: 5, 7: 6, 8: 7, 9: 8, 10: 9, 11: 10, 12: 11, 13: 12, 14: 13}
	m := lang.Mutant{Line: 12, Diff: "@@ -1,6 +1,5 @@\n func f() {\n-\t// c\n-\ta := 0\n+\ta := 1\n \tb := 1\n \tb++\n \tb++\n" +
		"@@ -9,5 +8,5 @@\n \tb++\n \tb++\n \tb++\n-\tg()\n+\t_ = g\n }\n"}

	got, ok := MovedBack(m, old, kept)

	want := lang.Mutant{Line: 13, Diff: "@@ -3 +3 @@\n-\t// c\n-\ta := 0\n+\ta := 1\n@@ -13 +12 @@\n-\tg()\n+\t_ = g\n"}
	if got != want || !ok {
		t.Errorf("got %+v, %v, want %+v, true", got, ok, want)
	}
}

// A diff without a hunk moves nothing back: a mutant with no change would
// run as the unmutated code.
func TestMovedBackNoHunk(t *testing.T) {
	got, ok := MovedBack(lang.Mutant{Line: 1, Diff: "--- Original\n+++ New\n"}, "a\n", map[int]int{1: 1})

	if got != (lang.Mutant{}) || ok {
		t.Errorf("got %+v, %v, want nothing", got, ok)
	}
}
