package runner

import (
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/testrun"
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
	r, cause, _, problem = askNamed(vcs, l, c, testrun.NamedQ{Root: root, Files: files, Names: names, UnitsOf: of})
	return r, cause, problem
}

// NamedUnits is NamedResult with each unit's result, run or stored (#1403).
func NamedUnits(vcs vcs.VCS, l lang.Language, c Config, root string, files map[string]string, names []string) (r lang.Result, cause string, units map[lang.UnitID]bool, problem string) {
	return askNamed(vcs, l, c, testrun.NamedQ{Root: root, Files: files, Names: names})
}

// askNamed is the port's answer to q (Results): a run that timed out is amber
// by that cause, and a problem has no result.
func askNamed(vcs vcs.VCS, l lang.Language, c Config, q testrun.NamedQ) (r lang.Result, cause string, units map[lang.UnitID]bool, problem string) {
	a := Results(vcs, l, c).Named(q)
	if a.TimedOut {
		return lang.Amber, "timeout", a.Units, ""
	}
	if a.Problem != "" {
		return lang.Amber, "", nil, a.Problem
	}
	return a.Result, a.Cause, a.Units, ""
}
