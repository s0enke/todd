package result

import (
	"os"
	"slices"
	"strings"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/vcs"
)

// coverageRun is the coverage run of a production edit's affected units
// (every unit if nil), in a copy of root with files set. A wide and
// complete run leaves a proven map of that copy's tree, whatever its results
// (#1767, Q140); the log says whether, or why not. It is wide, its gate
// open, if the units are more than 1 in 100 of those of the last green's
// map.
//
// The caller chose units against its own read of the last green, in its own
// copy. If another session moves the last green or edits root before the
// reads here, a carried result can be of another tree: #1768 has to close
// this before a check reads proven maps.
func coverageRun(vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string, units []lang.Unit) (ran []lang.Unit, timedOut bool, problem string) {
	from, known := base.Map(root)                                              // before the run: a check of another session may move it meanwhile
	own, problem := runner.ShadowWith(vcs, root, files, runner.VendorOf(l)...) // no test ran in it yet
	if problem != "" {
		return nil, false, problem
	}
	defer func() { _ = os.RemoveAll(own) }()
	wide := known && weight(units, from.Map)*100 > len(from.Map.Units) // no map: nothing says how wide the run is
	return chosenRun(vcs, l, c, root, files, choice{units: units, from: from, lastGreen: len(from.Map.Units), wide: wide, dir: own, list: listing(l, c, own)})
}

// chosenRun is the coverage run of a production edit's affected units, as
// ch has them, in ch's copy of root with files set. If ch's gate is open, a
// complete run leaves a proven map of that copy's tree, whatever its results
// (#1767, Q140); the log says whether, or why not.
func chosenRun(vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string, ch choice) (ran []lang.Unit, timedOut bool, problem string) {
	m, now, ran, timedOut, problem := runner.CoverageRunIn(vcs, l, c, root, ch.dir, files, ch.units, ch.units == nil)
	gate, why := "open", ""
	switch {
	case !ch.wide:
		gate, why = "closed", "gate-closed"
	case timedOut:
		why = "timeout"
	case problem != "":
		why = "run-failed"
	case !complete(ch.units, ran):
		why = "unrun"
	default:
		why = saveProven(l, root, now, ch, ran, m)
	}
	c.LogLine("proven map", "gate", gate, "asked", weight(ch.units, ch.from.Map), "last_green_units", ch.lastGreen, "ran", len(ran), "saved", why == "", "why", why)
	return ran, timedOut, problem
}

// saveProven saves the proven map of now, the tree of ch's copy: the
// results of ran, which m has too, and the chosen map's for the units not
// affected. It says why it could not, "" if it did.
func saveProven(l lang.Language, root string, now covcache.Tree, ch choice, ran []lang.Unit, m lang.CoverageMap) (why string) {
	deps, testPackages := packagesOf(l, ch.list)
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

// weight is how many units a run of the affected units (every unit if nil)
// asks for: those of m it covers, and one for each that covers none, such
// as a new test.
func weight(units []lang.Unit, m lang.CoverageMap) int {
	if units == nil {
		return len(m.Units)
	}
	n := 0
	for _, u := range m.Units {
		if slices.ContainsFunc(units, func(a lang.Unit) bool { return covers(a, u) }) {
			n++
		}
	}
	for _, a := range units {
		if !slices.ContainsFunc(m.Units, func(u lang.Unit) bool { return covers(a, u) }) {
			n++
		}
	}
	return n
}

// complete says whether ran has a result at all, and one for each of units
// (every unit if nil) asked for by name.
func complete(units, ran []lang.Unit) bool {
	return len(ran) > 0 && !slices.ContainsFunc(units, func(a lang.Unit) bool {
		return a.Test != "" && !slices.ContainsFunc(ran, func(u lang.Unit) bool { return covers(a, u) })
	})
}

// covers says whether a run of a runs u: a itself, a data set of it, or a
// test of the package that a names whole.
func covers(a, u lang.Unit) bool {
	return a.Package == u.Package && (a.Test == "" || a.Test == u.Test || strings.HasPrefix(u.Test, a.Test+"/"))
}
