package runner

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// A run expected to take some time stops at twice that plus 10 s, rounded
// to the second (Q84): pass 2's units, mutago's mutants and caught's runs
// all take their limit from this one rule.
func TestLimit(t *testing.T) {
	for _, tc := range []struct{ expected, want time.Duration }{
		{3 * time.Second, 16 * time.Second},
		{1400 * time.Millisecond, 13 * time.Second},
		{1200 * time.Millisecond, 12 * time.Second},
		{10 * time.Minute, 20*time.Minute + 10*time.Second},
	} {
		if got := Limit(tc.expected); got != tc.want {
			t.Errorf("Limit(%v) = %v, want %v (2× + 10 s, rounded to 1 s)", tc.expected, got, tc.want)
		}
	}
}

// A pass-2 run of units gets a test-runner timeout of twice their times in
// the coverage map plus 10 s (#396), no timing run. The watchdog keeps the
// plain test timeout, so building the tests never counts, unless the units'
// own limit is longer: then it follows that limit, or it kills a set of slow
// units before their runner timeout. A unit the map has not timed (a map
// from before #396) leaves the plain timeout.
func TestUnitsLimit(t *testing.T) {
	c := ConfigFrom([]string{"TODD_TEST_TIMEOUT=15m"})
	timed := []lang.Unit{{Test: "TestA", Elapsed: time.Second}, {Test: "TestB", Elapsed: 2 * time.Second}}

	if got := UnitsLimit(c, timed); got.UnitTimeout != 16*time.Second || got.TestTimeout != 15*time.Minute {
		t.Errorf("timed units: runner timeout %v, watchdog %v; want 16s (2×3 s + 10 s), 15m", got.UnitTimeout, got.TestTimeout)
	}
	slow := []lang.Unit{{Test: "TestA", Elapsed: 4 * time.Minute}, {Test: "TestB", Elapsed: 6 * time.Minute}}
	if got := UnitsLimit(c, slow); got.UnitTimeout != 20*time.Minute+10*time.Second || got.TestTimeout != 20*time.Minute+10*time.Second {
		t.Errorf("slow units: runner timeout %v, watchdog %v; want 20m10s (2×10 m + 10 s) for both", got.UnitTimeout, got.TestTimeout)
	}
	if got := UnitsLimit(c, append(timed, lang.Unit{Test: "TestOld"})); got.UnitTimeout != 0 {
		t.Errorf("a unit not timed: runner timeout %v, want none (the plain timeout)", got.UnitTimeout)
	}
}
