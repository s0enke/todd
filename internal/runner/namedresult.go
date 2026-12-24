package runner

import (
	"maps"
	"os"
	"slices"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/vcs"
)

// NamedResult runs the tests of names in a shadow copy of root with files set,
// through the per-tree store (Q88, #1040): the next run of the same tree takes
// each name's stored result and runs only the names without one. A green or red
// run stores each name's result; an amber run (a timeout) stores none. A run
// that cannot start, or a shadow that cannot be made, is a problem.
func NamedResult(vcs vcs.VCS, l lang.Language, c Config, root string, files map[string]string, names []string) (r lang.Result, cause, problem string) {
	r, cause, _, problem = NamedUnits(vcs, l, c, root, files, names)
	return r, cause, problem
}

// NamedByUnits is NamedResult that first takes the names whose units each
// have a stored result for the tree, from any run of it (#1077). of gives
// every unit a run of a name runs, by name. Units runs build only their own
// packages, so it takes none, and does not ask of, unless a run by name saw
// the whole tree build (Q88). A name of no unit runs.
func NamedByUnits(vcs vcs.VCS, l lang.Language, c Config, root string, files map[string]string, names []string, of func() map[string][]lang.UnitID) (r lang.Result, cause, problem string) {
	known := map[lang.UnitID]bool{}
	rest := names
	var byName []string // the taken names that a run by name stored too
	store := c.Outcomes.Start(vcs, c)
	if _, built := store.Get(files, buildsCommand); built {
		unitsOf := of()
		rest = slices.DeleteFunc(slices.Clone(names), func(n string) bool {
			var units []lang.Unit
			for _, u := range unitsOf[n] {
				units = append(units, lang.Unit{Package: u[0], Test: u[1]})
			}
			stored, left := storedResults(vcs, c, files, units)
			if len(stored) == 0 || len(left) > 0 {
				return false
			}
			maps.Copy(known, stored)
			if _, ok := store.Get(files, namedCommand(n)); ok {
				byName = append(byName, n)
			}
			return true
		})
	}
	if len(known) == 0 {
		return NamedResult(vcs, l, c, root, files, names)
	}
	taken := len(names) - len(rest)
	c.LogLine("store hit", "store", "names by unit", "hits", taken, "runs", len(rest)) // the hit rate (#698)
	if len(rest) == 0 {
		return settled(known), "", ""
	}
	r, cause, problem = NamedResult(vcs, l, c, root, files, rest)
	if cause == "zero-tests" { // no match, or a package that failed before its tests: only a run with a test tells
		if len(byName) == taken { // each had such a run: its results answer, another run would ask for the same rest
			names = byName
		}
		return NamedResult(vcs, l, c, root, files, names)
	}
	if r == lang.Green { // it comes with no problem
		r = settled(known)
	}
	return r, cause, problem
}

// NamedUnits is NamedResult with each unit's result, run or stored (#1403).
func NamedUnits(vcs vcs.VCS, l lang.Language, c Config, root string, files map[string]string, names []string) (r lang.Result, cause string, units map[lang.UnitID]bool, problem string) {
	r, cause, units = runNamed(vcs, c, files, names, func(rest []string) (lang.Result, string, map[lang.UnitID]bool) {
		shadow, prob := ShadowWith(vcs, root, files, VendorOf(l)...)
		if prob != "" {
			problem = prob
			return lang.Amber, "shadow", nil
		}
		defer func() { _ = os.RemoveAll(shadow) }()
		stdout, exit, timedOut, err := c.Run(shadow, c.TestTimeout, l.NamedTestsCommand(c.TestTimeout, rest))
		if timedOut {
			return lang.Amber, "timeout", nil
		}
		if err != nil {
			problem = "todd could not run the tests (" + err.Error() + "): check TODD_EXEC and that Docker or the toolchain runs"
			return lang.Amber, "run", nil
		}
		LogFailures(l, c.Exec, stdout)
		res, cse := l.Parse(stdout)
		putBuilds(vcs, c, files, res, cse, exit)
		return res, cse, l.UnitResults(stdout)
	})
	if problem != "" {
		return lang.Amber, "", nil, problem
	}
	return r, cause, units, ""
}
