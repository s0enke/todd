package base

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A red the adapter gives a cause is red for a reason no unit carries (a Go
// package that fails outside its tests): a pre-existing failure beside it
// does not settle it green (#1214).
func TestSettledKeepsACausedRed(t *testing.T) {
	units := map[lang.UnitID]bool{{".", "test_old"}: false, {".", "test_new"}: true}
	counted := map[lang.UnitID]bool{{".", "test_new"}: true}

	r, cause := Settled(lang.Red, "package-failed", units, counted)

	if r != lang.Red || cause != "package-failed" {
		t.Errorf("Settled = %v %q, want red package-failed: the package's failure is no unit's", r, cause)
	}
}
