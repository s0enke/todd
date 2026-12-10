package base

import (
	"maps"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// Without git and without a record there is no map: nothing is
// pre-existing, and every failure counts, as before #561.
func TestCountedWithoutMap(t *testing.T) {
	now := map[lang.UnitID]bool{{".", "test_old"}: false, {".", "test_new"}: true}

	if got := CountedUnits(lang.CoverageMap{}, nil, nil, now); !maps.Equal(got, now) {
		t.Errorf("Counted = %v, want %v", got, now)
	}
}
