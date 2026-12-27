package result

import (
	"slices"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/vcs"
)

// chosenRun is the coverage run of a production edit's affected units, as
// ch has them, in ch's copy of root with files set. If ch's gate is open, a
// complete run leaves a proven map of that copy's tree, whatever its results
// (#1767, Q140); the log says whether, or why not.
func chosenRun(vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string, ch choice) (ran []lang.Unit, timedOut bool, problem string) {
	gate, why := "open", ""
	var list func() ([]byte, int, bool, error)
	if !ch.wide {
		gate, why = "closed", "gate-closed"
	} else {
		list = c.Listing(ch.dir, l.DepsCommand()) // before the run, which may leave files in the copy (#1834)
	}
	m, now, ran, timedOut, problem := runner.CoverageRunIn(vcs, l, c, root, ch.dir, files, ch.units, ch.units == nil)
	switch {
	case list == nil:
	case timedOut:
		why = "timeout"
	case problem != "":
		why = "run-failed"
	case !complete(notEnded(ch.units, m.Whole), ran) || lost(ch, now, ran, m.Whole):
		why = "unrun"
	default:
		why = saveProven(l, list, root, now, ch, ran, m)
	}
	c.LogLine("proven map", "gate", gate, "asked", covcache.Weight(ch.units, ch.from.Map), "last_green_units", ch.lastGreen, "ran", len(ran), "saved", why == "", "why", why)
	return ran, timedOut, problem
}

// notEnded are the units of no test in whole, which ran to its end: one of
// such a test that has no result is gone (#2060).
func notEnded(units []lang.Unit, whole []lang.UnitID) []lang.Unit {
	return slices.DeleteFunc(slices.Clone(units), func(u lang.Unit) bool {
		return slices.ContainsFunc(whole, func(w lang.UnitID) bool { return covcache.Covers(lang.Unit{Package: w[0], Test: w[1]}, u) })
	})
}

// lost says whether ran has no result for a unit of the chosen map that the
// run was asked for and whose test is still in now, such as a data set
// behind one that panicked. A proven map without it would hide it from the
// next check (Q140). A unit of a test in whole, which ran to its end, is
// gone: renamed or dropped (#2060). Of any other test nothing tells a gone
// data set from one behind a panic, so it counts as lost. A new top-level
// test cannot be missed: the adapters that list packages run each one in its
// own process.
func lost(ch choice, now covcache.Tree, ran []lang.Unit, whole []lang.UnitID) bool {
	has := map[lang.UnitID]bool{}
	for _, u := range ran {
		has[lang.UnitID{u.Package, u.Test}] = true
	}
	return slices.ContainsFunc(notEnded(covcache.Forget(ch.from.Map, covcache.Gone(ch.from, now)).Units, whole), func(u lang.Unit) bool {
		asked := ch.units == nil || slices.ContainsFunc(ch.units, func(a lang.Unit) bool { return covcache.Covers(a, u) })
		return asked && !has[lang.UnitID{u.Package, u.Test}]
	})
}

// depsListed is the adapter's dependency tree of the project that list lists
// and, for a lang.TestPackager, its test packages (#629), from the one
// listing; nil if it cannot be listed.
func depsListed(l lang.Language, list func() ([]byte, int, bool, error)) (map[string][]string, []string) {
	stdout, exit, timedOut, err := list()
	deps, perr := l.ParseDeps(stdout)
	if err != nil || exit != 0 || timedOut || perr != nil {
		return nil, nil
	}
	t, ok := l.(lang.TestPackager)
	if !ok {
		return deps, nil
	}
	dirs, _ := t.ParseTestPackages(stdout) // the stream ParseDeps read: none if it does not parse
	return deps, dirs
}

// saveProven saves the proven map of now, the tree of ch's copy that list
// lists: the results of ran, which m has too, and the chosen map's for the
// units not affected. It says why it could not, "" if it did.
func saveProven(l lang.Language, list func() ([]byte, int, bool, error), root string, now covcache.Tree, ch choice, ran []lang.Unit, m lang.CoverageMap) (why string) {
	deps, testPackages := depsListed(l, list)
	if deps == nil {
		return "deps"
	}
	if ch.units != nil {
		var whole []string // packages run whole
		for _, u := range ch.units {
			if u.Test == "" {
				whole = append(whole, u.Package)
			}
		}
		// m has kept results of other trees: only its run's count here.
		rerun := lang.CoverageMap{Units: ran, Unseen: m.Unseen, Packages: m.Packages}
		m = covcache.Merge(covcache.Moved(covcache.Forget(ch.from.Map, slices.Concat(ch.units, ran)), ch.from.Tree, now), rerun, whole...)
	}
	if covcache.SaveProven(root, covcache.Cache{Tree: now, Map: m, Deps: deps, TestPackages: testPackages}) != nil {
		return "write"
	}
	return ""
}

// complete says whether ran has a result at all, and one for each of units
// (every unit if nil) asked for by name.
func complete(units, ran []lang.Unit) bool {
	return len(ran) > 0 && !slices.ContainsFunc(units, func(a lang.Unit) bool {
		return a.Test != "" && !slices.ContainsFunc(ran, func(u lang.Unit) bool { return covcache.Covers(a, u) })
	})
}
