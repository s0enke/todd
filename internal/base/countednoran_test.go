package base

import (
	"maps"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A failed unit with no code it ran (a panic writes no coverage) counts as
// running everything, as covcache's rule has it: any touched file touches it.
func TestCountedFailedWithoutRan(t *testing.T) {
	m := lang.CoverageMap{Units: []lang.Unit{{Package: ".", Test: "test_panics", Failed: true}}}
	now := map[lang.UnitID]bool{{".", "test_panics"}: false}

	if got := CountedUnits(m, nil, map[string]bool{"calc.toy": true}, now); !maps.Equal(got, now) {
		t.Errorf("Counted = %v, want %v", got, now)
	}
}
