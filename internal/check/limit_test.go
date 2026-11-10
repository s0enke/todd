package check

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// A pass-2 run of units gets a test-runner timeout of twice their times in
// the coverage map plus 10 s (#396), no timing run. The watchdog keeps the
// plain test timeout, so building the tests never counts, unless the units'
// own limit is longer: then it follows that limit, or it kills a set of slow
// units before their runner timeout. A unit the map has not timed (a map
// from before #396) leaves the plain timeout.
func TestUnitsLimit(t *testing.T) {
	c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=15m"})
	timed := []lang.Unit{{Test: "TestA", Elapsed: time.Second}, {Test: "TestB", Elapsed: 2 * time.Second}}

	if got := runner.UnitsLimit(c, timed); got.UnitTimeout != "16s" || got.TestTimeout != "15m" {
		t.Errorf("timed units: runner timeout %q, watchdog %q; want 16s (2×3 s + 10 s), 15m", got.UnitTimeout, got.TestTimeout)
	}
	slow := []lang.Unit{{Test: "TestA", Elapsed: 4 * time.Minute}, {Test: "TestB", Elapsed: 6 * time.Minute}}
	if got := runner.UnitsLimit(c, slow); got.UnitTimeout != "20m10s" || got.TestTimeout != "20m10s" {
		t.Errorf("slow units: runner timeout %q, watchdog %q; want 20m10s (2×10 m + 10 s) for both", got.UnitTimeout, got.TestTimeout)
	}
	if got := runner.UnitsLimit(c, append(timed, lang.Unit{Test: "TestOld"})); got.UnitTimeout != "" {
		t.Errorf("a unit not timed: runner timeout %q, want none (the plain timeout)", got.UnitTimeout)
	}
}
