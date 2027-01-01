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
	a.Result, a.Cause, a.Results = withStored(known, a.Result, a.Cause, a.Results)
	return a
}

// Named takes the names whose units each have a stored result, then those that
// a run by name stored, and asks Inner for the others, for nothing if each is
// taken. A rest that gives zero tests is gone beside a name that a run by name
// stored. Beside names taken by their units alone it may also be a package
// that failed before its tests, which only a run with a test tells: those
// names then run with the rest, unless each has a stored run by name too.
func (r Results) Named(q testrun.NamedQ) testrun.NamedA {
	byUnit, whose, taken, rest := r.Check.storedByUnits(q)
	byName, whoseNamed, left := r.Check.storedByName(q, rest)
	r.Check.emitNamed(len(q.Names), len(left), append(whose, whoseNamed...)...)
	a := r.runNamed(q, left, byName)
	if len(byUnit) == 0 {
		return a
	}
	if a.Cause == "zero-tests" && !a.TimedOut && a.Problem == "" {
		byName, _, left = r.Check.storedByName(q, taken)
		if len(left) > 0 {
			left = append(left, rest...)
		}
		return r.runNamed(q, left, byName)
	}
	a.Result, a.Cause, a.Units = withStored(byUnit, a.Result, a.Cause, a.Units)
	return a
}

// runNamed asks Inner for names, those of q left to run, stores what it gives
// and adds known, the stored results of the others. Nothing runs if q has
// names and none is left.
func (r Results) runNamed(q testrun.NamedQ, names []string, known map[lang.UnitID]bool) testrun.NamedA {
	if len(names) == 0 && len(q.Names) > 0 {
		return testrun.NamedA{Result: settled(known), Units: known}
	}
	q.Names, q.UnitsOf = names, nil
	a := r.Inner.Named(q)
	r.Check.putNamed(q, a)
	a.Result, a.Cause, a.Units = withStored(known, a.Result, a.Cause, a.Units)
	return a
}

// withStored is a run's result, cause and units with the stored results known
// added, if there are any: they decide beside a green run and beside one of
// zero tests.
func withStored(known map[lang.UnitID]bool, r lang.Result, cause string, ran map[lang.UnitID]bool) (lang.Result, string, map[lang.UnitID]bool) {
	if len(known) == 0 {
		return r, cause, ran
	}
	maps.Copy(known, ran)
	if r == lang.Green || cause == "zero-tests" {
		r, cause = settled(known), ""
	}
	return r, cause, known
}
