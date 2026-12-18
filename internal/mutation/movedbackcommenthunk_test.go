package mutation

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A far hunk of mutago's diff may only drop a comment line, which Kept has
// no entry for (#1502). The nearest context line Kept knows places it, and
// the lines from there to the comment must read in old as they are.
func TestMovedBackCommentHunk(t *testing.T) {
	b := strings.Repeat("\tb++\n", 7)
	second := "@@ -10,5 +9,5 @@\n \tb++\n \tb++\n \tb++\n-\tg()\n+\t_ = g\n }\n"
	movedSecond := "@@ -14 +13 @@\n-\tg()\n+\t_ = g\n"
	kept := map[int]int{1: 1, 3: 2, 6: 5, 7: 6, 8: 7, 9: 8, 10: 9, 11: 10, 12: 11, 13: 12, 14: 13, 15: 14}
	for _, tc := range []struct {
		name string
		old  string
		kept map[int]int
		m    lang.Mutant
		want lang.Mutant
		ok   bool
	}{
		{"the kept line before is nearer",
			"func f() {\n\tx := 9\n\ta := 0\n\t// c\n\t// d\n\tb := 1\n" + b + "\tg()\n}\n", kept,
			lang.Mutant{Line: 13, Diff: "@@ -1,7 +1,6 @@\n func f() {\n \ta := 0\n-\t// c\n \t// d\n \tb := 1\n \tb++\n \tb++\n" + second},
			lang.Mutant{Line: 14, Diff: "@@ -3 +3 @@\n \ta := 0\n-\t// c\n" + movedSecond}, true},
		{"the kept line after is nearer",
			"func f() {\n\tx := 9\n\ta := 0\n\t// c\n\t// d\n\tb := 1\n" + b + "\tg()\n}\n", kept,
			lang.Mutant{Line: 13, Diff: "@@ -1,7 +1,6 @@\n func f() {\n \ta := 0\n \t// c\n-\t// d\n \tb := 1\n \tb++\n \tb++\n" + second},
			lang.Mutant{Line: 14, Diff: "@@ -5 +5 @@\n-\t// d\n \tb := 1\n" + movedSecond}, true},
		{"kept lines as near before and after",
			"func f() {\n\tx := 9\n\ta := 0\n\t// c\n\tb := 1\n" + b + "\tg()\n}\n",
			map[int]int{1: 1, 3: 2, 5: 4, 6: 5, 7: 6, 8: 7, 9: 8, 10: 9, 11: 10, 12: 11, 13: 12, 14: 13},
			lang.Mutant{Line: 12, Diff: "@@ -1,6 +1,5 @@\n func f() {\n \ta := 0\n-\t// c\n \tb := 1\n \tb++\n \tb++\n" +
				"@@ -9,5 +8,5 @@\n \tb++\n \tb++\n \tb++\n-\tg()\n+\t_ = g\n }\n"},
			lang.Mutant{Line: 13, Diff: "@@ -3 +3 @@\n \ta := 0\n-\t// c\n@@ -13 +12 @@\n-\tg()\n+\t_ = g\n"}, true},
		{"no kept line before, one after a line deleted past it",
			"func f() {\n\t// x\n\t// c\n\t// y\n\t// z\n\tb := 1\n\tdel()\n\tb++\n}\n",
			map[int]int{1: 1, 6: 6, 8: 7, 9: 8},
			lang.Mutant{Line: 6, Diff: "@@ -2,6 +2,5 @@\n \t// x\n-\t// c\n \t// y\n \t// z\n \tb := 1\n \tb++\n"},
			lang.Mutant{Line: 6, Diff: "@@ -3 +3 @@\n-\t// c\n \t// y\n \t// z\n \tb := 1\n"}, true},
		{"a line deleted between the kept line and the comment",
			"func f() {\n\ta := 0\n\tx := 9\n\t// c\n\t// d\n\tb := 1\n" + b + "\tg()\n}\n",
			map[int]int{1: 1, 2: 2, 6: 5, 7: 6, 8: 7, 9: 8, 10: 9, 11: 10, 12: 11, 13: 12, 14: 13, 15: 14},
			lang.Mutant{Line: 13, Diff: "@@ -1,7 +1,6 @@\n func f() {\n \ta := 0\n-\t// c\n \t// d\n \tb := 1\n \tb++\n \tb++\n" + second},
			lang.Mutant{}, false},
		{"no context line kept",
			"func f() {\n\tx := 9\n\ta := 0\n\t// c\n\t// d\n\tb := 1\n" + b + "\tg()\n}\n",
			map[int]int{11: 10, 12: 11, 13: 12, 14: 13, 15: 14},
			lang.Mutant{Line: 13, Diff: "@@ -1,7 +1,6 @@\n func f() {\n \ta := 0\n-\t// c\n \t// d\n \tb := 1\n \tb++\n \tb++\n" + second},
			lang.Mutant{}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := MovedBack(tc.m, tc.old, tc.kept)

			if got != tc.want || ok != tc.ok {
				t.Errorf("got %+v, %v, want %+v, %v", got, ok, tc.want, tc.ok)
			}
		})
	}
}
