package runner

import (
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/outcomes"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/vcs"
)

// storedResults are the stored results of units with files set (Q88), and
// the units without one, as the cache of c's check takes them.
func storedResults(vcs vcs.VCS, c Config, files map[string]string, units []lang.Unit) (known map[lang.UnitID]bool, rest []lang.Unit) {
	check := cacheOf(vcs, c)
	return check.Take(testrun.UnitsQ{Root: check.Root, Files: files, Units: units})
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

// putResults stores each of results, a run's with its cause, for the tree
// with files set (Q88), as the cache of c's check does.
func putResults(vcs vcs.VCS, c Config, files map[string]string, results map[lang.UnitID]bool, cause string) {
	check := cacheOf(vcs, c)
	check.Put(testrun.UnitsQ{Root: check.Root, Files: files}, testrun.UnitsA{Cause: cause, Results: results})
}
