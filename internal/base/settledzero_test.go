package base

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A run that gave no result (the test command did not start) is no red:
// stored pre-existing failures beside it do not settle it green (roborev
// 450).
func TestSettledKeepsNoResult(t *testing.T) {
	units := map[lang.UnitID]bool{{".", "test_old"}: false, {".", "test_new"}: true}
	counted := map[lang.UnitID]bool{{".", "test_new"}: true}

	r, cause := Settled(0, "", units, counted)

	if r != 0 || cause != "" {
		t.Errorf("Settled = %v %q, want no result", r, cause)
	}
}
