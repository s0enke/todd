package runner

import (
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/vcs"
)

// storedResults are the stored results of units with files set (Q88), and
// the units without one, as the cache of c's check takes them.
func storedResults(vcs vcs.VCS, c Config, files map[string]string, units []lang.Unit) (known map[lang.UnitID]bool, rest []lang.Unit) {
	check := cacheOf(vcs, c)
	return check.Take(testrun.UnitsQ{Root: check.Root, Files: files, Units: units})
}

// putResults stores each of results, a run's with its cause, for the tree
// with files set (Q88), as the cache of c's check does.
func putResults(vcs vcs.VCS, c Config, files map[string]string, results map[lang.UnitID]bool, cause string) {
	check := cacheOf(vcs, c)
	check.Put(testrun.UnitsQ{Root: check.Root, Files: files}, testrun.UnitsA{Cause: cause, Results: results})
}

// buildsCommand is the key in the store of "every package of the tree
// builds" (#1077): only a run by name, which builds them all, writes it.
func buildsCommand(func([]lang.Unit) time.Duration) []string { return []string{"builds"} }
