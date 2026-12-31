package covcache

import (
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
)

// An answer naming only tests the map does not have keeps its line's key,
// with no units (Q102, #857): the provider's tests did not run, so the
// line is unrun, neither ignored nor left out.
func TestCoveringTestsUnmappedTestsKeepTheKey(t *testing.T) {
	provided := lang.Line{File: "p.go", Line: 3}
	standing := func([]lang.Line) (map[lang.Line]lang.Stand, error) {
		return map[lang.Line]lang.Stand{provided: {Tests: []lang.Unit{{Package: "p", Test: "TestSkipped"}}}}, nil
	}

	got, ignored, err := covermap.CoveringTests(lang.CoverageMap{}, []lang.Line{provided}, standing)

	units, keyed := got[provided]
	if err != nil || !keyed || len(units) != 0 || ignored[provided] {
		t.Errorf("got %v, ignored %v (%v); want %v keyed with no units, not ignored", got, ignored, err, provided)
	}
}
