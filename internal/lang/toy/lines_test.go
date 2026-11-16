package toy

import (
	"maps"
	"slices"
	"testing"
)

// ChangedFuncs names the functions whose lines, head and closing brace
// included, hold a changed line; nil for a change outside any function:
// the whole package. parsed: add is lines 2-4, X=1 line 5, helper 6-8.
func TestChangedFuncs(t *testing.T) {
	for _, c := range []struct {
		changed []int
		want    []string
	}{
		{[]int{2}, []string{"add"}},
		{[]int{4}, []string{"add"}},
		{[]int{3, 4}, []string{"add"}},
		{[]int{3, 7}, []string{"add", "helper"}},
		{[]int{3, 5}, nil},
	} {
		changed := map[int]bool{}
		for _, l := range c.changed {
			changed[l] = true
		}

		got, err := Toy{}.ChangedFuncs([]byte(parsed), changed)

		if err != nil || !slices.Equal(got, c.want) || (got == nil) != (c.want == nil) {
			t.Errorf("%v: got %q (%v), want %q", c.changed, got, err, c.want)
		}
	}
}

// Each body line of a function is a statement of its own: toy's rule.
func TestStatementLines(t *testing.T) {
	got, err := Toy{}.StatementLines([]byte(parsed))

	want := map[int]int{3: 3, 7: 7, 10: 10}
	if err != nil || !maps.Equal(got, want) {
		t.Errorf("got %v (%v), want %v", got, err, want)
	}
}
