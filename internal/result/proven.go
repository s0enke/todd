package result

import (
	"slices"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/staleness"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/vcs"
)

// chosenRun is the coverage run of a production edit's affected units, as
// ch has them, in ch's copy of root with files set. If ch's gate is open, a
// complete run leaves a proven map of that copy's tree, whatever its results
// (#1767, Q140); the log says whether, or why not, and how many data sets
// the map notes as missing (#2060).
func chosenRun(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string, ch choice) (ran []lang.Unit, timedOut bool, problem string) {
	gate, why := "open", ""
	var list func() ([]byte, int, bool, error)
	if !ch.wide {
		gate, why = "closed", "gate-closed"
	} else {
		list = c.Listing(ch.dir, l.DepsCommand()) // before the run, which may leave files in the copy (#1834)
	}
	m, now, ran, timedOut, problem := runwire.CoverageRunIn(kept, vcs, l, c, root, ch.dir, files, ch.units, ch.units == nil)
	switch {
	case list == nil:
	case timedOut:
		why = "timeout"
	case problem != "":
		why = "run-failed"
	case !complete(ch.units, ran):
		why = "unrun"
	default:
		missing, lost := unreported(ch, now, ran)
		if lost {
			why = "unrun"
			break
		}
		ch.missing = missing
		why = saveProven(kept, l, list, root, now, ch, ran, m)
	}
	c.Emit(domainevent.ProvenMapDecided{Gate: gate, Asked: covermap.Weight(ch.units, ch.from.Map), LastGreenUnits: ch.lastGreen, Ran: len(ran), Saved: why == "", Why: why, Missing: len(ch.missing)})
	return ran, timedOut, problem
}

// unreported are the data sets that the chosen map knows or notes as
// missing, that the run was asked for or brought its table's own result in
// place of, whose test is still in now, and that ran has no result for
// (#2060): renamed, dropped, skipped or behind one that panicked, as nothing
// tells which. A proven map without a note of them would
// hide them from the next check (Q140). lost says whether a top-level test
// asked for whole has no result at all, its own or one of a data set. A new
// top-level test cannot be missed: the adapters that list packages run each
// one in its own process.
func unreported(ch choice, now covermap.Tree, ran []lang.Unit) (missing []lang.UnitID, lost bool) {
	has := map[lang.UnitID]bool{}
	for _, u := range ran {
		has[lang.UnitID{u.Package, u.Test}] = true
	}
	asked := func(u lang.Unit) bool {
		return ch.units == nil || slices.ContainsFunc(ch.units, func(a lang.Unit) bool { return covermap.Covers(a, u) })
	}
	known := lang.CoverageMap{Units: slices.Clone(ch.from.Map.Units)}
	for _, id := range ch.from.Missing {
		known.Units = append(known.Units, lang.Unit{Package: id[0], Test: id[1]})
	}
	replaced := func(u lang.Unit) bool { // saveProven forgets it for its table's own result, asked for or not
		return slices.ContainsFunc(ran, func(r lang.Unit) bool { return covermap.Covers(r, u) })
	}
	for _, u := range covermap.Forget(known, staleness.Gone(ch.from, now)).Units {
		if has[lang.UnitID{u.Package, u.Test}] || !asked(u) && !replaced(u) {
			continue
		}
		top := lang.Unit{Package: u.Package, Test: lang.TopTest(u.Test)}
		if asked(top) && !slices.ContainsFunc(ran, func(r lang.Unit) bool { return covermap.Covers(top, r) }) {
			return nil, true
		}
		if u.Test != top.Test {
			missing = append(missing, lang.UnitID{u.Package, u.Test})
		}
	}
	return missing, false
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
// units not affected, with ch's missing data sets noted. It says why it could
// not, "" if it did.
func saveProven(kept testrun.KeptMaps, l lang.Language, list func() ([]byte, int, bool, error), root string, now covermap.Tree, ch choice, ran []lang.Unit, m lang.CoverageMap) (why string) {
	stdout, exit, timedOut, err := list()
	deps, testPackages := depsListed(l, func() ([]byte, int, bool, error) { return stdout, exit, timedOut, err })
	if deps == nil {
		return "deps"
	}
	var hashes map[string]string
	if e, ok := l.(lang.ImportEdger); ok {
		hashes, _ = e.ParseImportEdges(stdout) // the stream ParseDeps read: none if it does not parse
	}
	var whole []string // packages run whole
	if ch.units != nil {
		for _, u := range ch.units {
			if u.Test == "" {
				whole = append(whole, u.Package)
			}
		}
		// m has kept results of other trees: only its run's count here.
		rerun := m
		rerun.Units = ran
		m = covermap.Merge(staleness.Moved(covermap.Forget(ch.from.Map, slices.Concat(ch.units, ran)), ch.from.Tree, now), rerun, whole...)
	}
	edges, orders := provenEdges(ch, now, hashes, whole)
	if kept.SaveProven(root, covermap.Taken{Tree: now, Map: m, Deps: deps, TestPackages: testPackages, Missing: ch.missing, Edges: edges, Orders: orders}) != nil {
		return "write"
	}
	return ""
}

// provenEdges are the hash of the imports and the order of initialization
// that each result of a package in the proven map of now was made with
// (#2233). hashes are those of now, and whole are the packages that ran whole.
// A package has none if its hash changed and it did not run whole: the choice
// of the units does not read the hash, so some of its results are of the
// order before. A refresh from the map then runs it whole.
func provenEdges(ch choice, now covermap.Tree, hashes map[string]string, whole []string) (edges map[string]string, orders map[string][]string) {
	edges, orders = map[string]string{}, map[string][]string{}
	for pkg, hash := range hashes {
		same := ch.from.Edges[pkg] == hash && ch.from.Tree.Environment == now.Environment
		if same || ch.units == nil || slices.Contains(whole, pkg) {
			edges[pkg] = hash
		}
		if order := ch.from.Orders[pkg]; same && order != nil {
			orders[pkg] = order
		}
	}
	return edges, orders
}

// complete says whether ran has a result at all, and one for each top-level
// test of units (every unit if nil) asked for by name. A data set asked for
// by name may have none (#2060).
func complete(units, ran []lang.Unit) bool {
	return len(ran) > 0 && !slices.ContainsFunc(units, func(a lang.Unit) bool {
		return a.Test != "" && a.Test == lang.TopTest(a.Test) && !slices.ContainsFunc(ran, func(u lang.Unit) bool { return covermap.Covers(a, u) })
	})
}
