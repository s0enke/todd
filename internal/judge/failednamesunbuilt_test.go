package judge

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// failedNames names a package whose tests do not build (its unit with no
// test) as such, beside a failed test of another package.
func TestFailedNamesUnbuilt(t *testing.T) {
	s := State{Result: lang.Red, Units: map[lang.UnitID]bool{{"geo", ""}: false, {"calc", "TestA"}: false, {"calc", "TestB"}: true}}

	if got, want := failedNames(s), "calc TestA, geo (its tests do not build) fail"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
