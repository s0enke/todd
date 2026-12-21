package covcache

import (
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
)

// A standing answer may name tests directly (Q102, #857): the coverage
// map's units of those names, by package and test, cover the line, next
// to the covering units of its lines, each unit once. A line with tests
// only is not ignored.
func TestCoveringTestsNamedTests(t *testing.T) {
	use := lang.Unit{Package: "p", Test: "TestUse", Ran: []lang.Block{{File: "p.go", From: 20, To: 20}}}
	otherUse := lang.Unit{Package: "q", Test: "TestUse", Ran: []lang.Block{{File: "p.go", From: 20, To: 20}}}
	provided := lang.Unit{Package: "p", Test: "TestProvided", Ran: []lang.Block{{File: "p.go", From: 30, To: 30}}}
	otherProvided := lang.Unit{Package: "q", Test: "TestProvided", Ran: []lang.Block{{File: "p.go", From: 40, To: 40}}}
	cov := lang.CoverageMap{Units: []lang.Unit{use, otherUse, provided, otherProvided}}
	testsOnly, both := lang.Line{File: "p.go", Line: 3}, lang.Line{File: "p.go", Line: 4}
	standing := func([]lang.Line) (map[lang.Line]lang.Stand, error) {
		return map[lang.Line]lang.Stand{
			testsOnly: {Tests: []lang.Unit{{Package: "p", Test: "TestProvided"}}},
			both:      {Lines: []lang.Line{{File: "p.go", Line: 20}}, Tests: []lang.Unit{{Package: "p", Test: "TestProvided"}, {Package: "p", Test: "TestUse"}}},
		}, nil
	}

	got, ignored, err := covermap.CoveringTests(cov, []lang.Line{testsOnly, both}, standing)

	want := map[lang.Line][]lang.Unit{testsOnly: {provided}, both: {use, otherUse, provided}}
	if err != nil || len(ignored) != 0 || !reflect.DeepEqual(got, want) {
		t.Errorf("covering %v, ignored %v (%v); want %v, none ignored", got, ignored, err, want)
	}
}
