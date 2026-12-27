package cached

import (
	"maps"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/testrun"
)

// Results answers for the results of tests from those Check has stored: Inner
// runs only the rest.
type Results struct {
	Inner testrun.Results
	Check Check
}

// Units asks Inner for the units without a stored result and for the
// first-pass units, which have none (#418), and stores what it gives. A rest
// that gives zero tests is gone (Q88): the stored results decide.
func (r Results) Units(q testrun.UnitsQ) testrun.UnitsA {
	known, rest := r.Check.Take(q)
	if len(known) > 0 && len(rest) == 0 && len(q.First) == 0 {
		return testrun.UnitsA{Result: settled(known), Results: known}
	}
	q.Units = rest
	a := r.Inner.Units(q)
	r.Check.Put(q, a)
	if len(known) == 0 {
		return a
	}
	maps.Copy(known, a.Results)
	a.Results = known
	if a.Result == lang.Green || a.Cause == "zero-tests" {
		a.Result, a.Cause = settled(known), ""
	}
	return a
}
