package mutation

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A unit of the package that ran a file outside the reach keeps the whole
// tree's key wherever it stands in the map (#1389, roborev 996): after
// another package's unit too.
func TestPassOneMappedByKeysOnTheWholeTreeAfterAnotherPackagesUnit(t *testing.T) {
	cov := lang.CoverageMap{Units: []lang.Unit{
		{Package: "example/other", Test: "test_one", Ran: []lang.Block{{File: "other/other.toy", From: 2, To: 2}}},
		{Package: "example/calc", Test: "test_add", Ran: []lang.Block{{File: "other/other.toy", From: 2, To: 2}}},
	}}

	if hits := childReachKeyHits(t, cov); len(hits) != 0 {
		t.Errorf("store hits %v, want none: the answer is keyed on the whole tree", hits)
	}
}
