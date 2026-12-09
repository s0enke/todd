package cycle

import (
	"maps"
	"testing"
)

// The lines git's diff keeps from old to new, each with its line in new
// (#1194), counting a last line without a newline.
func TestKeptLines(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		old, new string
		want     map[int]int
	}{
		{"a\nb\nc\n", "a\nB\nc\nd\n", map[int]int{1: 1, 3: 3}},
		{"a\nb", "x\na\nb", map[int]int{1: 2, 2: 3}},
		{"", "a\n", map[int]int{}},
	} {
		got, problem := KeptLines("calc.go", []byte(c.old), []byte(c.new))

		if !maps.Equal(got, c.want) || problem != "" {
			t.Errorf("%q -> %q: got %v, %q; want %v", c.old, c.new, got, problem, c.want)
		}
	}
}
