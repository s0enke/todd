package cycle

import (
	"maps"
	"strings"
	"testing"
)

// A diff's changed lines are its hunks' new lines; a header that does not
// read is a problem that names it (#638).
func TestDiffLines(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		diff    string
		want    map[int]bool
		problem string
	}{
		{"--- a/head\n+++ b/new\n@@ -1 +1,2 @@\n-x\n+y\n+z\n@@ -9,0 +11 @@\n+w\n", map[int]bool{1: true, 2: true, 11: true}, ""},
		{"@@ -1 +x @@\n", nil, "todd could not read the diff of calc.go (@@ -1 +x @@)"},
	} {
		got, problem := diffLines("calc.go", c.diff)

		if !maps.Equal(got, c.want) || problem != c.problem {
			t.Errorf("%q: got %v, %q; want %v, %q", strings.SplitN(c.diff, "\n", 2)[0], got, problem, c.want, c.problem)
		}
	}
}

// A hunk header's new lines are its +new[,n] span: n lines from new, one
// without n; a header git never writes reads as none (#638).
func TestHunkLines(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		header  string
		from, n int
		ok      bool
	}{
		{"@@ -1 +x @@", 0, 0, false},
		{"@@ -1 +5 @@", 5, 1, true},
		{"@@ -1,2 +5,3 @@", 5, 3, true},
		{"@@ -4 +5,0 @@", 5, 0, true},
	} {
		from, n, ok := hunkLines(c.header)

		if from != c.from || n != c.n || ok != c.ok {
			t.Errorf("%q: got %d, %d, %v; want %d, %d, %v", c.header, from, n, ok, c.from, c.n, c.ok)
		}
	}
}
