// Package refactor judges a test edit after which the tests pass (Q56): a
// refactor step if they passed before it too and still detect every mutant
// they detected before.
package refactor

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lost"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/result"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/staleness"
	"github.com/s0enke/todd/internal/testedit"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/vcs"
)

// BeforeResult is the tests' result before a test edit in package pkg.
func BeforeResult(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root, pkg string) (lang.Result, string, string) {
	before := lang.Green
	var cause, problem string
	since := base.For(vcs, l, root, c) // the last green (Q86, #559), else T0 (#560)
	if result.TestOnly(vcs, l, root, since, nil) {
		// The package's tests, old version: they include the dirty tests and
		// are what the mutants run, so they also time the per-mutant timeout.
		var names []string
		names, problem = packageTests(l, root, pkg)
		names = append(names, result.DirtyTests(vcs, l, root, since, nil)...)
		switch {
		case problem != "":
		case len(names) == 0: // no affected test: green without a run
		default:
			before, cause, problem = runner.NamedByUnits(vcs, l, c, root, nil, names, func() map[string][]lang.UnitID { return unitsOnDisk(kept, vcs, l, c, root) })
		}
	} else {
		before, cause, problem = result.Of(kept, vcs, l, c, root, nil)
	}
	return before, cause, problem
}

// unitsOnDisk are the units of each test name in root's tree (#1077): every
// test file that declares the name, in the package the coverage map has for
// the file's dir. A dir the map does not know, or no map, gives package "",
// of which no result is stored, so the name runs. None if a file cannot be
// read: it may declare any name. None too for a language without a list of
// its test files (PHP): there a class can inherit a test no file of it
// declares.
func unitsOnDisk(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root string) map[string][]lang.UnitID {
	tree, err := staleness.Scan(vcs, root, l)
	if _, ok := l.(lang.BuiltTestFileser); !ok || err != nil {
		return nil
	}
	m, _ := base.Map(kept, l, c, root)
	units := map[string][]lang.UnitID{}
	for f := range tree.Files {
		if l.Classify(f) != lang.Test {
			continue
		}
		read, ok := tree.Tests[f]
		if !ok {
			return nil
		}
		pkg := testedit.PackageOf(m.Map, f)
		for name := range read.Tests {
			units[name] = append(units[name], lang.UnitID{pkg, name})
		}
	}
	return units
}

// OfGated judges a test edit after which the tests pass (#12), or a
// removal step that stays red (Q111): a refactor step if they passed
// before too and still detect every mutant they detected before
// (production files of the test file's package; the code its tests ran in
// a package without any, #180, or when they ran none of its own, #484). after is the tests'
// state after the edit, its facts included (#1001); gate is the cycle-end
// gate the caller runs when the test edit leaves the verdict to it (#1147).
func OfGated(broker runner.MapsBroker, kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string, after judge.State, gate func() judge.Verdict) judge.Verdict {
	return ofWith(broker, kept, vcs, l, c, root, file, content, after, gate)
}

// RemovalStep judges a removal's test deletions, at each step, against the
// last green (#1026, #1028): before the edit a broken test fails or doesn't
// build.
func RemovalStep(broker runner.MapsBroker, kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string, after judge.State) judge.Verdict {
	v := LastGreenCheck(broker, kept, vcs, l, c, root, file, content, after)
	if v.Verdict == "allow" && after.Result == lang.Red {
		return judge.Allowed("red", after)
	}
	return v
}

// passingRunOf gives, for the last green's map, the run of only the units that
// pass after the edit of file to content, by the map of the tree with that
// edit (#2128). It asks for that map once, and only for a target.
func passingRunOf(broker runner.MapsBroker, vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string, after judge.State) func(lang.CoverageMap) lastGreenRun {
	selOf := passingSelectionOf(broker.For(vcs, l, c), l, c, root, map[string]string{file: content}, after)
	return func(cov lang.CoverageMap) lastGreenRun {
		return passingRun{sel: sync.OnceValue(func() mutation.Selection { return selOf(cov) }), vcs: vcs, broker: broker}
	}
}

// passingSelectionOf gives, for the last green's map, the selection of
// only the units that pass after the edit, as after says (#1028, #1362), by
// m's map of root's tree with files, the edit, set (#2128).
func passingSelectionOf(m testrun.Maps, l lang.Language, c runner.Config, root string, files map[string]string, after judge.State) func(lang.CoverageMap) mutation.Selection {
	passed := []lang.UnitID{} // none passing: not nil, which would run every test
	for u, ok := range after.Units {
		if ok {
			passed = append(passed, u)
		}
	}
	return func(cov lang.CoverageMap) mutation.Selection {
		var leftOut []lang.UnitID
		if after.Result == lang.Green { // the affected run ran too: a unit it left out ran no changed code and passes, as at the last green (#1270), if it is still there (#2128)
			for _, u := range cov.Units {
				id := lang.UnitID{u.Package, u.Test}
				if _, ran := after.Units[id]; !ran && !u.Failed { // a failure the last green kept fails on every mutant (roborev 704)
					leftOut = append(leftOut, id)
				}
			}
		}
		return mutation.BoundSelection(m, l, c, root, files, mutation.SelectionFacts{Passing: passed, LeftOut: leftOut, LastGreen: cov})
	}
}

// packageKinds says whether the package pkg holds production code and
// whether it holds tests.
func packageKinds(l lang.Language, root, pkg string) (production, tested bool, err error) {
	entries, err := packageEntries(root, pkg)
	for _, e := range entries {
		kind := l.Classify(filepath.Join(pkg, e.Name())) // by path: PHP's tests are what is under tests/
		production = production || (!e.IsDir() && kind == lang.Production)
		tested = tested || kind == lang.Test
	}
	return production, tested, err
}

// UnchangedSince judges the tests of file changed since the last green,
// also in steps todd did not judge (amber), against it (#1187): on the
// lines of production unchanged since then, moved back there by todd's line
// diff (#1194, #555).
func UnchangedSince(broker runner.MapsBroker, kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string) judge.Verdict {
	c.Route = "changed-tests-since"
	since := base.For(vcs, l, root, c)
	old, _ := since.File(vcs, root, file) // not at the last green: an empty version, so each of its tests is added (#1582)
	// A green test edit leaves the map behind its record (#1197).
	m, problem := base.MapInStep(kept, vcs, l, c, root, since)
	if problem != "" {
		return judge.Denied("todd-error", problem+mapWayOut(vcs, l, root, file, since))
	}
	if _, ok := base.Load(root); ok { // before the first last green the map is T0's own (#1422); not checked here, also if it is a lost record's (GreenMap)
		if f := m.Stale(vcs); f != "" {
			return judge.Denied("todd-error", "the last green's map is of another version of "+f+" (#1187)"+mapWayOut(vcs, l, root, file, since))
		}
	}
	// The other test files changed since then too, as they are on disk (#1192).
	edits := map[string][]byte{filepath.ToSlash(file): []byte(content)}
	addChangedTests(since, vcs, root, edits, l)
	if v, denied := lacksMap(edits, since, vcs, root, m, l, file); denied {
		return v
	}
	// A changed file keeps the lines the line diff leaves, moved to disk; its
	// changed lines are the gate's (#1194). A new file has none in the map,
	// and a deleted one keeps none. The edited file moves to content: the
	// judging runs on the tree with it (#1579).
	cov := m.Map
	keptLines := map[string]map[int]int{}
	changed := since.ChangedBy(vcs, root)
	if !slices.Contains(changed, filepath.ToSlash(file)) {
		changed = append(changed, filepath.ToSlash(file))
	}
	for _, f := range changed {
		was, _ := since.File(vcs, root, f)
		now, _ := os.ReadFile(filepath.Join(root, filepath.FromSlash(f)))
		if f == filepath.ToSlash(file) {
			now = []byte(content)
		}
		keptLines[f] = cycle.Kept(was, now)
		cov = covermap.Kept(cov, f, keptLines[f])
	}
	// back holds where each of was's mutants sits at the last green, for confirm.
	back := map[lang.Mutant]lang.Mutant{}
	was := func(sources map[string]string, missed []lang.Mutant, keep func(lang.Unit) bool) (map[lang.Mutant]bool, string) {
		// A mutant on a changed line is left to the gate's changed-line
		// mutants; one from a kept line moves back, or spans a changed line.
		var unchanged []lang.Mutant
		for _, mu := range missed {
			f := filepath.ToSlash(filepath.Clean(mu.File))
			k, changed := keptLines[f]
			switch {
			case !changed:
				back[mu] = mu
			case !slices.Contains(slices.Collect(maps.Values(k)), mu.Line):
				continue
			default:
				old, err := since.File(vcs, root, f)
				if err != nil { // it has kept lines, so the last green had it
					return nil, base.CouldNotRead(f, err)
				}
				var ok bool
				if back[mu], ok = mutation.MovedBack(mu, string(old), k); !ok {
					reason := spanningMutantReason(mu)
					return nil, reason
				}
			}
			unchanged = append(unchanged, mu)
		}
		return atLastGreenOf(kept, vcs, l, c, root, sources, unchanged, func(mu lang.Mutant, _, _ []byte) (lang.Mutant, bool) { return back[mu], true }, keep)
	}
	// Only what pass two leaves is confirmed at the last green, up to the
	// first that stands (#1504).
	confirm := func(sources map[string]string, lost []lang.Mutant, keep func(lang.Unit) bool) ([]lang.Mutant, string) {
		return confirmedAtLastGreenOf(kept, vcs, l, c, root, sources, lost, func(mu lang.Mutant, _, _ []byte) (lang.Mutant, bool) { return back[mu], true }, keep)
	}
	// Pass one runs each mutant against the tests that ran its function in
	// the map of the tree with the edit, as the gate does (Q82, Q126,
	// #1604); pass two reads the same map. With none, every test of its
	// package, and the selection line says why.
	edited := map[string]string{file: content}
	// A production edit (#1579): only the test files changed since. Which tests
	// a changed helper reaches is asked by its lines at the last green, so of
	// the map as recorded there: cov lacks its changed lines (#1864).
	judged := editsSince(vcs, l, root, file, old, content, since, m.Map)
	// Pass one's answers for a package are keyed on what its tests reach
	// (#1800); the runs at the last green keep the key of the whole tree.
	targets, _ := ranByEdits(edited, judged, l, root, cov)
	reach, built := mutation.ListReachOfTargets(vcs, l, c, root, file, content, targets)
	chosen := selectionRun{s: mutation.BoundSelection(broker.For(vcs, l, c), l, c, root, edited, mutation.SelectionFacts{File: file, Content: content, Reach: reach, Built: built}), vcs: vcs, broker: broker}
	run := sharedRun(chosen, l, c, root, edited, cov, judged) // a package runs once for all of them (#1799)
	v := judge.Allow("refactor")
	for _, e := range judged {
		if v = lostSinceOf(broker, vcs, l, run, c, root, edited, e.pkg, e.tests, cov, was, confirm); v.Verdict != "allow" {
			return v
		}
	}
	return v
}

// lacksMap denies, and says so, if the map m of the last green cannot judge
// a test file of edits that changed since then.
func lacksMap(edits map[string][]byte, since cycle.Base, vcs vcs.VCS, root string, m base.GreenMap, l lang.Language, file string) (judge.Verdict, bool) {
	for _, f := range slices.Sorted(maps.Keys(edits)) {
		was, err := since.File(vcs, root, f)
		if !m.Held() && err == nil && l.Classify(f) == lang.Test { // which tests its helpers reach is unknown (#1833)
			if adds, err := testedit.OnlyAdds(l, was, edits[f]); !adds || err != nil {
				return judge.Denied("todd-error", "todd has no map of the last green to judge "+f+" against, changed since then (#1833)"+mapWayOut(vcs, l, root, file, since)), true
			}
		}
		named, _ := l.Tests(was)
		is, _ := l.Tests(edits[f])
		for _, name := range m.Lacks(vcs, f) {
			// A test of the last green changed or removed is judged on the map's
			// coverage of it: none (no map) or an older one's is not the last green's.
			if is[name] != named[name] {
				return judge.Denied("todd-error", "todd has no map of the last green's "+name+", changed since then, to judge it against (#1187)"+mapWayOut(vcs, l, root, file, since)), true
			}
		}
	}
	return judge.Verdict{}, false
}

// spanningMutantReason is the todd-error for a mutant of a kept line that
// spans a changed line (#1194). Only one that pass two left missed comes
// here, so a test that detects it is the way out (Q135, #1643).
func spanningMutantReason(mu lang.Mutant) string {
	reason := "todd could not move the mutant " + mu.File + ":" + strconv.Itoa(mu.Line) + " " + mu.Mutator + " back to the last green: it spans a line changed since the last green (#1194), and no test detects it: add a test that detects it in a step of its own, then make the same edit again"
	return reason
}

func addChangedTests(since cycle.Base, vcs vcs.VCS, root string, edits map[string][]byte, l lang.Language) {
	for _, f := range since.ChangedBy(vcs, root) {
		if _, ok := edits[f]; !ok && l.Classify(f) == lang.Test {
			edits[f], _ = os.ReadFile(filepath.Join(root, filepath.FromSlash(f)))
		}
	}
}

// ChangedTestsSince judges an edit of file to content, before its green
// verdict moves the last green (#1579): each test file changed since then,
// also by a step todd did not see, is judged from its content there to
// disk, on the tree with the edit (editsSince, sharedRun). For a test
// edit, file is judged from its content there to content. No test file of
// the last green changed: no run, also with new ones (#1586). A judging
// logs one "changed tests since" line, unless the map run has a problem.
func ChangedTestsSince(broker runner.MapsBroker, kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string) judge.Verdict {
	since := base.For(vcs, l, root, c)
	var tests []string
	for _, f := range since.ChangedBy(vcs, root) {
		if _, err := since.File(vcs, root, f); err == nil && l.Classify(f) == lang.Test {
			tests = append(tests, f)
		}
	}
	if len(tests) == 0 {
		return judge.Allow("refactor")
	}
	c.Route = "changed-tests-since" // the map's runs too, not only UnchangedSince's
	start := time.Now()
	// A map behind its record is mapped again at the last green (#1197), here
	// for the line's map_ms: UnchangedSince then runs no map again. With no map
	// of the check's environment, the last green is mapped there (#1833).
	m := base.MapAgainst(kept, l, c, root, since)
	behind := !m.Held() || m.Behind() != ""
	var mapMs int64
	if behind {
		mapped := time.Now()
		problem := base.LastGreenMapped(kept, vcs, l, c, root)
		mapMs = time.Since(mapped).Milliseconds()
		if problem != "" {
			return judge.Denied("todd-error", problem+mapWayOut(vcs, l, root, file, since))
		}
	}
	v := UnchangedSince(broker, kept, vcs, l, c, root, file, content)
	if v.Cause == "test-weakened" {
		v.Reason += " (the tests changed since the last green, in " + strings.Join(tests, ", ") + "): put the tests back there, or go back to the last commit for the production code too"
	}
	c.LogLine("changed tests since", "tests", len(tests), "last_green_mapped", behind, "map_ms", mapMs, "ms", time.Since(start).Milliseconds(), "cause", v.Cause) // the route's cost (#1579)
	return v
}

func ofWith(broker runner.MapsBroker, kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string, after judge.State, gate func() judge.Verdict) judge.Verdict {
	// The caller ran the weakened-test check (Q71).
	after.Weakened = judge.Allow("red")
	if judge.Transition(lang.Test, judge.State{}, after).Next == judge.RemovalStep { // before the result before the edit is asked for: a removal step needs none
		return RemovalStep(broker, kept, vcs, l, c, root, file, content, after)
	}
	before, cause, problem := BeforeResult(kept, vcs, l, c, root, filepath.Dir(file))
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	switch o := judge.Transition(lang.Test, judge.State{Result: before, Cause: cause}, after); o.Next {
	case judge.Final:
		return o.Verdict
	case judge.TestLastGreen:
		// The tree before the edit was broken but production is the last
		// green's: judge against that last green, not the broken tree, which
		// detects nothing (#1104). The tests pass after it, so each may mutate,
		// with only the units that pass after it, as a removal step (#1328).
		return LastGreenCheck(broker, kept, vcs, l, c, root, file, content, after)
	case judge.OwnTestsAtLastGreen:
		// The cycle's own tests face the gates below once each fails
		// before the edit and at the last green (#1403).
		if own := OwnTestsFailed(vcs, l, c, root, file, content, after.OwnTests); own.Next == judge.Final {
			return own.Verdict
		}
		fallthrough
	case judge.OverImplementedGate:
		// The tests the edit touches are the last green's again: the cycle's
		// production faces the cycle-end gates (#1147), after the tests
		// changed since the last green face it (#1187). That step needs
		// mutants, so off skips it (#2261).
		if !c.MutantsOff {
			if v := UnchangedSince(broker, kept, vcs, l, c, root, file, content); v.Verdict != "allow" {
				return v
			}
		}
		return gate()
	}
	return TestRefactorCheck(broker, vcs, l, c, root, file, content)
}

// LastGreenCheck judges a test edit against the last green (#1104), with
// only the units that pass after it, as after says (#1328).
func LastGreenCheck(broker runner.MapsBroker, kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string, after judge.State) judge.Verdict {
	return lastGreenRunBy(broker, kept, vcs, l, c, root, file, content, passingRunOf(broker, vcs, l, c, root, file, content, after))
}

// TestRefactorCheck judges a test edit before and after which the tests
// pass (Q56): they must still detect every mutant they detected before it.
func TestRefactorCheck(broker runner.MapsBroker, vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string) judge.Verdict {
	if c.MutantsOff { // only mutants tell what the edit no longer detects (#2261)
		return judge.Allowed("refactor", judge.State{Result: lang.Green})
	}
	pkg := filepath.Dir(file)
	oldKept, problem := testedit.OldTestsKeptIn(l, c, root, file, content)
	switch {
	case problem != "":
		return judge.Denied("todd-error", problem)
	case oldKept:
		return judge.Allowed("refactor", judge.State{Result: lang.Green})
	}
	production, tested, err := packageKinds(l, root, pkg)
	if err != nil {
		return judge.Denied("todd-error", "todd could not list the package of "+file+" ("+err.Error()+")")
	}
	if !production {
		return testOnlyRefactor(broker, vcs, l, c, root, file, content)
	}
	if !tested {
		// No tests before the edit: they detected no mutant, none is lost.
		return judge.Allowed("refactor", judge.State{Result: lang.Green})
	}
	funcs, problem := testedit.Covered(broker, vcs, l, c, root, pkg, file, content)
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	if funcs != nil && len(funcs) == 0 {
		return testOnlyRefactor(broker, vcs, l, c, root, file, content) // what they ran is elsewhere (#484)
	}
	// The tests after the edit first (#185): a mutant they detect is not
	// lost, so only the rest, if any, run before it, each alone (#960).
	// A run of the whole package (nil funcs) goes through it too: it logs why (#1330).
	// The map is that of the tree after the edit: a check may move into a test
	// that did not run its code before (#2127).
	edited := map[string]string{file: content}
	sel := mutation.BoundSelection(broker.For(vcs, l, c), l, c, root, edited, mutation.SelectionFacts{File: file, Content: content})
	// Pass one through the detection map (#2132, Q94), under the key of the
	// whole tree: the mutated package's tests are the edited ones.
	targets := map[string]cycle.Target{pkg: {Funcs: funcs, Whole: funcs == nil}}
	survived, problem := mutation.PassOneMappedBy(broker, vcs, targets, l, sel, c, root, edited, func(lang.Mutant) bool {
		return true
	})
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	missed := map[lang.Mutant]bool{}
	for _, m := range survived {
		missed[m] = true
	}
	// Only the code under inspection (#499, as #493): a mutant missed on a
	// statement line the changed tests never ran, per the map of the tree
	// before the edit, was missed before it too, as the other tests did not
	// change. One on a line no test can run (Q102) stays, so does one whose
	// file can't be read or parsed (no statement lines), and so do all if
	// todd can't build the map, as rerunLost does. ponytail: those lines
	// could go through their standing lines (Q102).
	dropUnran(broker, missed, vcs, l, c, root, file, content)
	// The declarations the edited tests reach (#855): lost ones deny alone.
	gone, caught, problem := declarationsIn(broker, vcs, l, c, root, file, content, []string{pkg})
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	if v := judge.RefactorTests(gone, caught); v.Cause != "refactor" {
		return v
	}
	if len(missed) == 0 {
		return judge.Allowed("refactor", judge.State{Result: lang.Green})
	}
	was, problem := rerunLost(broker, vcs, l, c, root, pkg, missed, missed) // each alone, before the edit (Q89, #960)
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	return judge.RefactorLost(slices.Collect(maps.Keys(missed)), slices.Collect(maps.Keys(was)))
}

// dropUnran deletes from missed the mutants on statements that the edited
// tests do not run. Without a map of the tree it deletes none.
func dropUnran(broker runner.MapsBroker, missed map[lang.Mutant]bool, vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string) {
	if len(missed) > 0 {
		if cov, problem := testrun.UnitsMap(broker.For(vcs, l, c), root, nil); problem == "" {
			in, tests := testedit.EditedTests(cov, file, root, l, content)
			ran := covermap.RanBy(cov.Units, in, tests)
			for m := range missed {
				f := filepath.Clean(m.File)
				src, _ := os.ReadFile(filepath.Join(root, f))
				stmts, _ := l.StatementLines(src)
				if s, ok := stmts[m.Line]; ok && !ran[f][s] {
					delete(missed, m)
				}
			}
		}
	}
}

// testOnlyRefactor judges a test edit in a package without production code
// (#180): its mutants are in the code the edited tests ran, in other
// packages. A mutant is lost if a test detected it before the edit and none
// does after it.
func testOnlyRefactor(broker runner.MapsBroker, vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string) judge.Verdict {
	c.Route = "test-only"
	cov, problem := testrun.UnitsMap(broker.For(vcs, l, c), root, nil)
	targets, sources := testedit.RanTargets(l, root, cov, file, content)
	pkg, tests := testedit.EditedTests(cov, file, root, l, content)
	ran := covermap.RanBy(cov.Units, pkg, tests) // the code under inspection (#493)
	after := maps.Clone(sources)
	after[file] = content
	var missed []lang.Mutant
	if len(targets) > 0 { // without a target, as with a problem, nothing is mutated, and no map is needed
		reach, built := mutation.ListReachOfTargets(vcs, l, c, root, file, content, targets)
		sel := mutation.BoundSelection(broker.For(vcs, l, c), l, c, root, after, mutation.SelectionFacts{File: file, Content: content, Reach: reach, Built: built}) // one map of the tree after the edit (#2127), not one per function (#1325)
		// Pass one through the detection map (#657): the mutated packages'
		// tests are not the edited ones.
		missed, problem = mutation.PassOneMappedBy(broker, vcs, targets, l, sel, c, root, after, func(m lang.Mutant) bool {
			f := filepath.Clean(m.File)
			return ran[f][mutation.AtStatement(l, []byte(sources[f]), m).Line]
		})
	}
	var by map[lang.Mutant]lang.UnitID
	var before lang.CoverageMap
	if problem == "" {
		before, problem = testrun.UnitsMap(broker.For(vcs, l, c), root, sources)
	}
	var detected, keptLost []lang.Mutant
	if problem == "" {
		// Before the edit only the tests it changed or deleted, and those
		// that reach a helper it changed, differ: the others missed each
		// survivor after it already (#630). Without their names, all run.
		if tests != nil {
			before.Units = slices.DeleteFunc(slices.Clone(before.Units), func(u lang.Unit) bool {
				return u.Package != pkg || !slices.Contains(tests, lang.TopTest(u.Test))
			})
		}
		// The tests before the edit first, then pass two on what they
		// detected only (Q125, #1273).
		detected, problem = detectedFirst(missed, func(missed []lang.Mutant) ([]lang.Mutant, string) {
			left, at, problem := mutation.DetectedIn(vcs, l, c, root, sources, missed, before)
			by = at
			var held []lang.Mutant
			for _, m := range missed {
				if !slices.Contains(left, m) {
					held = append(held, m)
				}
			}
			return held, problem
		}, func(held []lang.Mutant) ([]lang.Mutant, string) {
			return mutation.PassTwo(broker, vcs, held, l, c, root, after)
		})
	}
	// A catch before the edit counts only once the unit that caught it,
	// run alone, catches it again (#549, Q89).
	if problem == "" {
		keptLost, problem = mutation.ConfirmLost(vcs, l, c, root, sources, detected, mutation.UnitOf(by))
	}
	// The declarations the edited tests reach there (#855): lost ones deny alone.
	var declGone, declWas map[lang.Mutant]bool
	if problem == "" {
		declGone, declWas, problem = declarationsIn(broker, vcs, l, c, root, file, content, slices.Sorted(maps.Keys(targets)))
	}
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	if v := judge.RefactorTests(declGone, declWas); v.Cause != "refactor" {
		return v
	}
	return judge.RefactorLost(detected, keptLost)
}

// rerunLost confirms the mutants a test edit lost through todd's own runs on
// root (#410): lost.Gone picks the lost mutants and the package's units from
// the map, and mutation.ConfirmLost reruns them, as mutago counts a timeout
// as a kill. A map todd can't build is its problem: with no tests to run,
// every mutant would stay lost (#960).
func rerunLost(broker runner.MapsBroker, vcs vcs.VCS, l lang.Language, c runner.Config, root, pkg string, missed, was map[lang.Mutant]bool) (map[lang.Mutant]bool, string) {
	cov, problem := testrun.UnitsMap(broker.For(vcs, l, c), root, nil)
	if problem != "" {
		return nil, problem
	}
	gone, units := lost.Gone(missed, was, cov, pkg)
	confirmed, problem := mutation.ConfirmLost(vcs, l, c, root, nil, gone, func(lang.Mutant) []lang.Unit { return units })
	keptLost := map[lang.Mutant]bool{}
	for _, m := range confirmed {
		keptLost[m] = true
	}
	return keptLost, problem
}

// packageTests names the tests in the test files of the package in dir
// (relative to root), as they are on disk.
func packageTests(l lang.Language, root, dir string) ([]string, string) {
	entries, err := packageEntries(root, dir)
	if err != nil {
		return nil, "todd could not list the package " + dir + " (" + err.Error() + ")"
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() || l.Classify(e.Name()) != lang.Test {
			continue
		}
		src, err := os.ReadFile(filepath.Join(root, dir, e.Name()))
		if err != nil {
			return nil, "todd could not read " + e.Name() + " (" + err.Error() + ")"
		}
		tests, err := l.Tests(src)
		if err != nil {
			return nil, "todd could not read the tests in " + e.Name() + " (" + err.Error() + ")"
		}
		names = slices.AppendSeq(names, maps.Keys(tests))
	}
	return names, ""
}
