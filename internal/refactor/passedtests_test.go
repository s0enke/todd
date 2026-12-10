package refactor

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A removal step's mutants run only the tests that pass after it, by their
// names: a unit's package is no test name.
func TestPassedTests(t *testing.T) {
	units := map[lang.UnitID]bool{{"pkg", "TestKept"}: true, {"pkg", "TestBroken"}: false}

	got := passedTests(units)

	if want := []string{"TestKept"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
