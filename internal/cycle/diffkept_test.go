package cycle

import (
	"maps"
	"strings"
	"testing"
)

// A --unified=0 diff keeps each old line outside its hunks, at its line
// moved by the lines the hunks before it add and remove (#1194); a header
// that does not read is a problem that names it.
func TestDiffKept(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		diff     string
		oldLines int
		want     map[int]int
		problem  string
	}{
		{"", 3, map[int]int{1: 1, 2: 2, 3: 3}, ""},
		{"--- a/head\n+++ b/new\n@@ -2 +2 @@\n-b\n+B\n", 3, map[int]int{1: 1, 3: 3}, ""},       // n omitted: one line
		{"@@ -1,0 +2,2 @@\n+x\n+y\n", 3, map[int]int{1: 1, 2: 4, 3: 5}, ""},                     // n=0 old: added after line 1
		{"@@ -2 +1,0 @@\n-b\n", 3, map[int]int{1: 1, 3: 2}, ""},                                  // n=0 new: removed
		{"@@ -0,0 +1 @@\n+x\n", 2, map[int]int{1: 2, 2: 3}, ""},                                  // added before line 1
		{"@@ -1 +1 @@\n-a\n+A\n", 2, map[int]int{2: 2}, ""},                                      // one hunk at line 1
		{"@@ -2 +2 @@\n-b\n\\ No newline at end of file\n+B\n", 2, map[int]int{1: 1}, ""},       // no newline at end
		{"@@ -1,2 +1 @@\n-a\n-b\n+A\n@@ -5,0 +5,2 @@\n+x\n+y\n", 6, map[int]int{3: 2, 4: 3, 5: 4, 6: 7}, ""},
		{"@@ -x +1 @@\n", 1, nil, "todd could not read the diff of calc.go (@@ -x +1 @@)"},
		{"@@ -1 +x @@\n", 1, nil, "todd could not read the diff of calc.go (@@ -1 +x @@)"},
	} {
		got, problem := diffKept("calc.go", c.diff, c.oldLines)

		if !maps.Equal(got, c.want) || problem != c.problem {
			t.Errorf("%q: got %v, %q; want %v, %q", strings.ReplaceAll(c.diff, "\n", "|"), got, problem, c.want, c.problem)
		}
	}
}
