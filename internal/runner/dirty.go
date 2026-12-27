package runner

import (
	"maps"
	"strings"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/outcomes"
	"github.com/s0enke/todd/internal/vcs"
)

// Dirty is the dirty-tests run of names in shadow, a shadow copy with
// files set (Q59): it takes each name's stored units for the tree (Q88,
// #595) and runs only the other names, which builds every package, as one
// run of all of them would. A green or red run stores each name's units,
// none for a name that matched nothing, and each test's result, as a
// units run does. stdout is the run's: none if nothing ran.
func Dirty(vcs vcs.VCS, l lang.Language, c Config, files map[string]string, shadow string, names []string) (r lang.Result, cause string, units map[lang.UnitID]bool, stdout []byte) {
	r, cause, units = runNamed(vcs, c, files, names, func(rest []string) (lang.Result, string, map[lang.UnitID]bool) {
		var exit int
		var timedOut bool
		var err error
		stdout, exit, timedOut, err = c.Run(shadow, c.TestTimeout, l.NamedTestsCommand(c.TestTimeout, rest))
		res, cse := l.Parse(stdout)
		if !timedOut && err == nil {
			putBuilds(vcs, c, files, res, cse, exit)
		}
		return res, cse, l.UnitResults(stdout)
	})
	return r, cause, units, stdout
}

// runNamed takes each name's stored units for the tree and runs only the rest
// through run, which must run them so every package builds, and stores each
// name's units and each test's result (Q88, #595, #1040). run is not called
// when each name has a stored result.
func runNamed(vcs vcs.VCS, c Config, files map[string]string, names []string, run func(rest []string) (lang.Result, string, map[lang.UnitID]bool)) (lang.Result, string, map[lang.UnitID]bool) {
	store := c.Outcomes.Start(vcs, c)
	known := map[lang.UnitID]bool{}
	var rest []string
	for _, n := range names {
		o, ok := store.Get(files, namedCommand(n))
		if !ok {
			rest = append(rest, n)
		}
		maps.Copy(known, o.Units)
	}
	if hits := len(names) - len(rest); hits > 0 {
		c.LogLine("store hit", "store", "tests", "hits", hits, "runs", len(rest)) // the hit rate (#698)
		if len(rest) == 0 {
			return settled(known), "", known
		}
	}
	r, cause, units := run(rest)
	if cause == "" {
		for _, n := range rest {
			if own := ofName(units, n); len(own) > 0 {
				store.Put(files, namedCommand(n), outcomes.Outcome{Result: settled(own), Units: own})
			}
		}
	}
	putResults(vcs, c, files, units, cause)
	if len(known) == 0 {
		return r, cause, units
	}
	maps.Copy(known, units)
	if r == lang.Green || cause == "zero-tests" {
		r, cause = settled(known), ""
	}
	return r, cause, known
}

// namedCommand is a dirty run name's key in the store: the units a run of
// it gave on the tree, in any package, its data sets too.
func namedCommand(name string) outcomes.Command {
	return func(func([]lang.Unit) time.Duration) []string { return []string{"named", name} }
}

// buildsCommand is the key in the store of "every package of the tree
// builds" (#1077): only a run by name, which builds them all, writes it.
func buildsCommand(func([]lang.Unit) time.Duration) []string { return []string{"builds"} }

// putBuilds stores that every package of the tree with files set builds
// (#1077), if a run by name that ended shows it.
func putBuilds(vcs vcs.VCS, c Config, files map[string]string, r lang.Result, cause string, exit int) {
	if showsBuild(r, cause, exit) {
		c.Outcomes.Start(vcs, c).Put(files, buildsCommand, outcomes.Outcome{Result: lang.Green})
	}
}

// ofName are the units of results that a run of the test name gave.
func ofName(results map[lang.UnitID]bool, name string) map[lang.UnitID]bool {
	own := map[lang.UnitID]bool{}
	for u, passed := range results {
		if u[1] == name || strings.HasPrefix(u[1], name+"/") {
			own[u] = passed
		}
	}
	return own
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
