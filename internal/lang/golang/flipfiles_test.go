package golang

import (
	"maps"
	"slices"
	"testing"
)

// Only the source of the interface-flip helper is a file in the shadow copy
// (#1808).
func TestFlipCommandWritesOnlyTheHelper(t *testing.T) {
	a := Go{}.FlipCommand("internal/mutation", map[string][]string{"box": {"Greet"}})

	if got := slices.Collect(maps.Keys(a.Files)); !slices.Equal(got, []string{".todd-flip/main.go"}) {
		t.Errorf("files %q, want the source alone", got)
	}
}
