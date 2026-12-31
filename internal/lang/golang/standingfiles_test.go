package golang

import (
	"maps"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// Only the source of the standing helper is a file in the shadow copy
// (#1808).
func TestStandingCommandWritesOnlyTheHelper(t *testing.T) {
	a := Go{}.StandingCommand([]lang.Line{{File: "calc/calc.go", Line: 3}})

	if got := slices.Collect(maps.Keys(a.Files)); !slices.Equal(got, []string{".todd-standing/main.go"}) {
		t.Errorf("files %q, want the source alone", got)
	}
}
