package base

import "testing"

// A run that gave no result (the test command did not start) is no red:
// stored pre-existing failures beside it do not settle it green (roborev
// 450).
func TestSettledKeepsNoResult(t *testing.T) {
	units := map[[2]string]bool{{".", "test_old"}: false, {".", "test_new"}: true}
	counted := map[[2]string]bool{{".", "test_new"}: true}

	r, cause := Settled(0, "", units, counted)

	if r != 0 || cause != "" {
		t.Errorf("Settled = %v %q, want no result", r, cause)
	}
}
