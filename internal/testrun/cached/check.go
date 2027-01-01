package cached

import (
	"maps"
	"slices"
	"time"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/outcomes"
	"github.com/s0enke/todd/internal/savedby"
	"github.com/s0enke/todd/internal/testrun"
)

// Check is the cache of a check: it reads and writes the stored results of
// units and of tests by name, by the rules below. Store gives the outcome
// store of the check, opened at the first need; nil, or a nil store: nothing
// is kept. Root is the root whose trees the store's keys are of, Confirm says
// that the check's runs are confirmation runs (Q89), and Log takes the
// metrics lines.
type Check struct {
	Store   func() *outcomes.Check
	Root    string
	Confirm bool
	Log     func(msg string, args ...any)
	Events  domainevent.Emitter // hears the hits and misses of Reports
}

// store is the store as far as it may answer q or keep its answer: none for
// another root's tree, which is no key of it (#1295), and for a run that the
// caller times, as a stored result has no time of now (Q136).
func (c Check) store(q testrun.UnitsQ) *outcomes.Check {
	if c.Store == nil || q.Root != c.Root || q.Timed {
		return nil
	}
	return c.Store()
}

// Take is whether each unit of q with a stored result for q's tree passed
// (Q88), and the units left to run: all of them in a confirmation run (Q89),
// and each whole package. It logs a hit or a miss (#698), nothing if it
// looked for no unit.
func (c Check) Take(q testrun.UnitsQ) (known map[lang.UnitID]bool, rest []lang.Unit) {
	known, _, rest = c.TakeFrom(q)
	return known, rest
}

// TakeFrom is Take, and whose each stored result is (#2084).
func (c Check) TakeFrom(q testrun.UnitsQ) (known map[lang.UnitID]bool, whose map[lang.UnitID]savedby.Clone, rest []lang.Unit) {
	known, whose = map[lang.UnitID]bool{}, map[lang.UnitID]savedby.Clone{}
	store := c.store(q)
	if store == nil || c.Confirm {
		return known, whose, q.Units
	}
	looked := false
	rest = slices.DeleteFunc(slices.Clone(q.Units), func(u lang.Unit) bool { // nil stays nil: every unit
		if u.Test == "" {
			return false
		}
		looked = true
		id := lang.UnitID{u.Package, u.Test}
		by, passed, ok := storedResult(store, q, id)
		if ok {
			known[id], whose[id] = passed, by
		}
		return ok
	})
	if len(known) > 0 {
		clones := savedby.Counted(slices.Collect(maps.Values(whose))...)
		c.Log("store hit", append([]any{"store", "tests", "hits", len(known), "runs", len(rest)}, clones...)...)
	} else if looked {
		c.Log("store miss", "store", "tests", "runs", len(rest))
	}
	return known, whose, rest
}

// storedResult is the stored result of the unit id for q's tree: whose it is,
// whether the unit passed, and whether there is one. It logs nothing.
func storedResult(store *outcomes.Check, q testrun.UnitsQ, id lang.UnitID) (whose savedby.Clone, passed, ok bool) {
	o, whose, _ := store.GetFrom(q.Files, unitKey(id))
	passed, ok = o.Units[id]
	return whose, passed, ok
}

// Put stores each result of a, a run's answer to q, for q's tree (Q88), none
// of an amber run: its failures are no test's own, but a panic, a build
// failure or a timeout.
func (c Check) Put(q testrun.UnitsQ, a testrun.UnitsA) {
	if a.Cause != "" {
		return
	}
	store := c.store(q)
	for id, passed := range a.Results {
		if ofDataSet(id, q.Units) {
			continue
		}
		result := map[lang.UnitID]bool{id: passed}
		store.Put(q.Files, unitKey(id), outcomes.Outcome{Result: settled(result), Units: result})
	}
}

// unitKey is a unit's key in the store: any run of the tree, the coverage
// run's too (Q98), gives the same result for it. Its kind was "tests" until
// #1077: such an entry may hold a test's pass from a run of one of its data
// sets, so none is read.
func unitKey(id lang.UnitID) outcomes.Command {
	return func(func([]lang.Unit) time.Duration) []string { return []string{"whole-tests", id[0], id[1]} }
}

// settled is red if a unit failed, else green.
func settled(results map[lang.UnitID]bool) lang.Result {
	for _, passed := range results {
		if !passed {
			return lang.Red
		}
	}
	return lang.Green
}

// ofDataSet says a run of units (every unit if nil) was asked for a data set
// of the test id (#1077): Go reports the test for it too, though its other
// data sets did not run, and that report may replace the one of a run of the
// whole test.
func ofDataSet(id lang.UnitID, units []lang.Unit) bool {
	test := lang.Unit{Package: id[0], Test: id[1]}
	return slices.ContainsFunc(units, func(u lang.Unit) bool { return u.Test != test.Test && covermap.Covers(test, u) })
}
