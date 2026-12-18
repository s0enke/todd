package runner

import (
	"fmt"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A long unit list, a unit repeated once per stale cause, is cut down with
// allocations that grow with the list, not with its square (#1532): once
// ran 18+ minutes on one in a hook. Names are long enough that a string
// built from one goes to the heap.
func TestOnceTakesALongListInLinearAllocations(t *testing.T) {
	var units []lang.Unit
	for i := range 2000 {
		units = append(units, lang.Unit{Package: fmt.Sprintf("p%d", i%2), Test: fmt.Sprintf("TestAUnitWithALongEnoughName%d/x%d", i%50, i%3)})
	}

	if got := len(once(units)); got != 150 { // 50 tests (each in one package) × 3 data sets
		t.Errorf("once kept %d units, want 150", got)
	}
	if allocs := testing.AllocsPerRun(1, func() { once(units) }); allocs > float64(len(units)) {
		t.Errorf("once made %v allocations on %d units, want at most %d", allocs, len(units), len(units))
	}
}
