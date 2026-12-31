package covcache

import (
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
)

// Lines that all have covering units of their own ask no standing answer
// (#852): a standing call runs the adapter.
func TestCoveringTestsOwnUnitsAskNothing(t *testing.T) {
	cov := lang.CoverageMap{Units: []lang.Unit{{Package: "p", Test: "TestOwn", Ran: []lang.Block{{File: "p.go", From: 10, To: 10}}}}}
	standing := func([]lang.Line) (map[lang.Line]lang.Stand, error) {
		t.Error("asked the standing answer")
		return nil, nil
	}

	if _, _, err := covermap.CoveringTests(cov, []lang.Line{{File: "p.go", Line: 10}}, standing); err != nil {
		t.Fatal(err)
	}
}
