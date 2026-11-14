package runner

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// A unit the map timed at any time above zero has a limit, however short
// its run was: only a unit without a time keeps the plain timeout.
func TestUnitsLimitOfShortestTime(t *testing.T) {
	t.Parallel()
	got := UnitsLimit(Config{}, []lang.Unit{{Test: "TestA", Elapsed: time.Nanosecond}})

	if got.UnitTimeout != 10*time.Second {
		t.Errorf("runner timeout %v, want 10s (2×1 ns + 10 s, rounded)", got.UnitTimeout)
	}
}
