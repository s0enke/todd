package runner

import (
	"maps"
	"slices"
	"time"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/outcomes"
	"github.com/s0enke/todd/internal/vcs"
)

// storedResults are the stored results of units with files set (Q88), and
// the units without one: all of them outside a check, in a confirmation
// run (Q89), or for a whole package.
func storedResults(vcs vcs.VCS, c Config, files map[string]string, units []lang.Unit) (known map[lang.UnitID]bool, rest []lang.Unit) {
	store := c.Outcomes.Start(vcs, c)
	known = map[lang.UnitID]bool{}
	rest = slices.DeleteFunc(slices.Clone(units), func(u lang.Unit) bool { // nil stays nil: all
		key := lang.UnitID{u.Package, u.Test}
		o, _ := store.Get(files, unitCommand(key))
		passed, ok := o.Units[key]
		take := ok && !c.Confirm && u.Test != ""
		if take {
			known[key] = passed
		}
		return take
	})
	return known, rest
}

// unitCommand is a unit's key in the store: any run of the tree, the
// coverage run's too (Q98), gives the same result for it. Its kind was
// "tests" until #1077: such an entry may hold a test's pass from a run of
// one of its data sets, so none is read.
func unitCommand(u lang.UnitID) outcomes.Command {
	return func(func([]lang.Unit) time.Duration) []string { return append([]string{"whole-tests"}, u[:]...) }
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

// ofWhole are results, those of a run of units (all if nil), without the
// tests of which the run was asked for a data set (#1077): Go reports the
// test for it too, though its other data sets did not run, and that report
// may replace the one of a run of the whole test.
func ofWhole(results map[lang.UnitID]bool, units []lang.Unit) map[lang.UnitID]bool {
	whole := maps.Clone(results)
	maps.DeleteFunc(whole, func(id lang.UnitID, _ bool) bool {
		test := lang.Unit{Package: id[0], Test: id[1]}
		return slices.ContainsFunc(units, func(u lang.Unit) bool { return u.Test != test.Test && covcache.Covers(test, u) })
	})
	return whole
}

// putResults stores each of results, a run's with its cause, for the tree
// with files set (Q88), none of an amber run.
func putResults(vcs vcs.VCS, c Config, files map[string]string, results map[lang.UnitID]bool, cause string) {
	if cause != "" { // an amber run's failures are no test's own: a panic, a build failure, a timeout
		return
	}
	store := c.Outcomes.Start(vcs, c)
	for u, passed := range results {
		store.Put(files, unitCommand(u), outcomes.Outcome{Result: settled(map[lang.UnitID]bool{u: passed}), Cause: cause, Units: map[lang.UnitID]bool{u: passed}})
	}
}
