package base

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A failed unit with no code it ran stays pre-existing while nothing is
// touched.
func TestCountedFailedWithoutRanUntouched(t *testing.T) {
	m := lang.CoverageMap{Units: []lang.Unit{{Package: ".", Test: "test_panics", Failed: true}}}

	if got := CountedUnits(m, nil, map[string]bool{}, map[lang.UnitID]bool{{".", "test_panics"}: false}); len(got) != 0 {
		t.Errorf("Counted = %v, want none", got)
	}
}
