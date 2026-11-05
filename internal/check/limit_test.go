package check

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// A pass-2 run of units gets a test-runner timeout of twice their times in
// the coverage map plus 10 s (#396), no timing run; the watchdog keeps the
// plain test timeout, so building the tests never counts. A unit the map
// has not timed (a map from before #396) leaves the plain timeout.
func TestUnitsLimit(t *testing.T) {
	c := ConfigFrom([]string{"TODD_TEST_TIMEOUT=15m"})
	timed := []lang.Unit{{Test: "TestA", Elapsed: time.Second}, {Test: "TestB", Elapsed: 2 * time.Second}}

	if got := unitsLimit(c, timed); got.unitTimeout != "16s" || got.testTimeout != "15m" {
		t.Errorf("timed units: runner timeout %q, watchdog %q; want 16s (2×3 s + 10 s), 15m", got.unitTimeout, got.testTimeout)
	}
	if got := unitsLimit(c, append(timed, lang.Unit{Test: "TestOld"})); got.unitTimeout != "" {
		t.Errorf("a unit not timed: runner timeout %q, want none (the plain timeout)", got.unitTimeout)
	}
}
