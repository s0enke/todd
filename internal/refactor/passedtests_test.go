package refactor

import (
	"slices"
	"testing"
)

// A removal step's mutants run only the tests that pass after it, by their
// names: a unit's package is no test name.
func TestPassedTests(t *testing.T) {
	units := map[[2]string]bool{{"pkg", "TestKept"}: true, {"pkg", "TestBroken"}: false}

	got := passedTests(units)

	if want := []string{"TestKept"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
