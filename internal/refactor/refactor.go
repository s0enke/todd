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
	"time"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lost"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/result"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testedit"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/vcs"
)

// Of judges a test edit after which the tests pass (#12): a
// refactor step if they passed before too and still detect every mutant
// they detected before (production files of the test file's package; in a
// package without any, the code its tests ran, #180).
func Of(l lang.Language, c runner.Config, root, file, content string) judge.Verdict {
	return OfWith(l, c, root, file, content, judge.State{Result: lang.Green})
}

// beforeResult is the tests' result before a test edit in package pkg.
func beforeResult(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root, pkg string) (lang.Result, string, string) {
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
			before, cause, problem = namedResult(vcs, l, c, root, names)
		}
	} else {
		before, cause, problem = result.Of(kept, vcs, l, c, root, nil)
	}
	return before, cause, problem
}

// OfGated is OfWith with gate, the cycle-end gate the caller runs when the
// test edit leaves the verdict to it (#1147).
func OfGated(mapsfor base.MapsBuilder, kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string, after judge.State, gate func() judge.Verdict) judge.Verdict {
	return ofWith(mapsfor, kept, vcs, l, c, root, file, content, after, gate)
}

// OfWith is Of with the tests' state after the edit, its facts included
// (#1001).
func OfWith(l lang.Language, c runner.Config, root, file, content string, after judge.State) judge.Verdict {
	return ofWith(base.MapsFor, base.Kept, git.Adapter{}, l, c, root, file, content, after, nil)
}

// removalStep judges a removal's test deletions, at each step, against the
// last green (#1026, #1028): before the edit a broken test fails or doesn't
// build.
func removalStep(mapsfor base.MapsBuilder, kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string, after judge.State) judge.Verdict {
	selOf := passingSelectionOf(l, c, root, after)
	v := lastGreenRunBy(mapsfor, kept, vcs, l, c, root, file, content, func(cov lang.CoverageMap) lastGreenRun { return selectionRun{selOf(cov)} })
	if v.Verdict == "allow" && after.Result == lang.Red {
		return judge.Allowed("red", after)
	}
	return v
}

// passingSelectionOf gives, for the last green's map, the selection of
// only the units that pass after the edit, as after says (#1028, #1362).
func passingSelectionOf(l lang.Language, c runner.Config, root string, after judge.State) func(lang.CoverageMap) mutation.Selection {
	passed := []lang.UnitID{} // none passing: not nil, which would run every test
	for u, ok := range after.Units {
		if ok {
			passed = append(passed, u)
		}
	}
	return func(cov lang.CoverageMap) mutation.Selection {
		units := passed
		if after.Result == lang.Green { // the affected run ran too: a unit it left out ran no changed code and passes, as at the last green (#1270)
			for _, u := range cov.Units {
				id := lang.UnitID{u.Package, u.Test}
				if _, ran := after.Units[id]; !ran && !u.Failed { // a failure the last green kept fails on every mutant (roborev 704)
					units = append(units, id)
				}
			}
		}
		return mutation.NewSelection(l, c, root, mutation.SelectionFacts{Map: cov, Passing: units})
	}
}

// packageKinds says whether the package pkg holds production code and
// whether it holds tests.
func packageKinds(l lang.Language, root, pkg string) (production, tested bool, err error) {
	entries, err := os.ReadDir(filepath.Join(root, pkg))
	for _, e := range entries {
		kind := l.Classify(filepath.Join(pkg, e.Name())) // by path: PHP's tests are what is under tests/
		production = production || (!e.IsDir() && kind == lang.Production)
		tested = tested || kind == lang.Test
	}
	return production, tested, err
}

// unchangedSince judges the tests of file changed since the last green,
// also in steps todd did not judge (amber), against it (#1187): on the
// lines of production unchanged since then, moved back there by todd's line
// diff (#1194, #555).
func unchangedSince(mapsfor base.MapsBuilder, kept_ testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string) judge.Verdict {
	since := base.For(vcs, l, root, c)
	old, _ := since.File(root, file) // not at the last green: none, so for Go all of its package's tests
	m, _ := base.Map(kept_, root)
	r, _ := base.Load(root) // TestsBackToLastGreen had it
	for _, u := range m.Map.Units {
		for _, b := range u.Ran {
			// A green test edit moves the record, not the map (base.TestEdited);
			// a file git does not list (gitignored) is in the map only.
			if h, listed := r.Files[b.File]; listed && l.Classify(b.File) == lang.Production && m.Of.Files[b.File] != h {
				return judge.Denied("todd-error", "the last green's map is of another version of "+b.File+" (#1187)")
			}
		}
	}
	// The other test files changed since then too, as they are on disk (#1192).
	edits := map[string][]byte{filepath.ToSlash(file): []byte(content)}
	addChangedTests(since, vcs, root, edits, l)
	for _, f := range slices.Sorted(maps.Keys(edits)) {
		was, _ := since.File(root, f)
		named, _ := l.Tests(was)
		is, _ := l.Tests(edits[f])
		for _, name := range slices.Sorted(maps.Keys(named)) { // the same edit, the same message
			// A test of the last green changed or removed is judged on the map's
			// coverage of it: none (no map) or an older one's is not the last green's.
			if is[name] != named[name] && m.Of.Tests[f].Tests[name] != named[name] {
				return judge.Denied("todd-error", "todd has no map of the last green's "+name+", changed since then, to judge it against (#1187)")
			}
		}
	}
	// A changed file keeps the lines the line diff leaves, moved to disk; its
	// changed lines are the gate's (#1194). A new file has none in the map,
	// and a deleted one keeps none. The edited file moves to content: the
	// judging runs on the tree with it (#1579).
	cov := m.Map
	kept := map[string]map[int]int{}
	changed := since.ChangedBy(vcs, root)
	if !slices.Contains(changed, filepath.ToSlash(file)) {
		changed = append(changed, filepath.ToSlash(file))
	}
	for _, f := range changed {
		was, _ := since.File(root, f)
		now, _ := os.ReadFile(filepath.Join(root, filepath.FromSlash(f)))
		if f == filepath.ToSlash(file) {
			now = []byte(content)
		}
		kept[f] = cycle.Kept(was, now)
		cov = covermap.Kept(cov, f, kept[f])
	}
	// back holds where each of was's mutants sits at the last green, for confirm.
	back := map[lang.Mutant]lang.Mutant{}
	was := func(sources map[string]string, missed []lang.Mutant, keep func(lang.Unit) bool) (map[lang.Mutant]bool, string) {
		// A mutant on a changed line is left to the gate's changed-line
		// mutants; one from a kept line moves back, or spans a changed line.
		var unchanged []lang.Mutant
		for _, mu := range missed {
			f := filepath.ToSlash(filepath.Clean(mu.File))
			k, changed := kept[f]
			switch {
			case !changed:
				back[mu] = mu
			case !slices.Contains(slices.Collect(maps.Values(k)), mu.Line):
				continue
			default:
				old, _ := since.File(root, f)
				var ok bool
				if back[mu], ok = mutation.MovedBack(mu, string(old), k); !ok {
					return nil, "todd could not move the mutant " + mu.File + ":" + strconv.Itoa(mu.Line) + " " + mu.Mutator + " back to the last green: it spans a line changed since the last green (#1194)"
				}
			}
			unchanged = append(unchanged, mu)
		}
		return atLastGreenOf(kept_, vcs, l, c, root, sources, unchanged, func(mu lang.Mutant, _, _ []byte) (lang.Mutant, bool) { return back[mu], true }, keep)
	}
	// Only what pass two leaves is confirmed at the last green, up to the
	// first that stands (#1504).
	confirm := func(sources map[string]string, lost []lang.Mutant, keep func(lang.Unit) bool) ([]lang.Mutant, string) {
		return confirmedAtLastGreenOf(kept_, vcs, l, c, root, sources, lost, func(mu lang.Mutant, _, _ []byte) (lang.Mutant, bool) { return back[mu], true }, keep)
	}
	// Pass one runs each mutant against the tests that ran its function in
	// the map of the tree with the edit, as the gate does (Q82, Q126,
	// #1604); pass two reads the same map. With none, every test of its
	// package, and the selection line says why.
	now, problem := testrun.UnitsMap(mapsfor.With(vcs).For(l, c), root, map[string]string{file: content})
	chosen := selectionRun{mutation.NewSelection(l, c, root, mutation.SelectionFacts{Map: now, File: file, Content: content, MapProblem: problem})}
	// A production edit (#1579): only the test files changed since.
	v := judge.Allow("refactor")
	if l.Classify(file) == lang.Test {
		v = lostSince(mapsfor, kept_, vcs, l, chosen, c, root, file, old, content, cov, was, confirm)
	}
	return otherTestsSince(mapsfor, kept_, vcs, l, chosen, c, root, file, content, since, cov, was, v, confirm)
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
// disk, on the tree with the edit, as otherTestsSince does. For a test
// edit, file is judged from its content there to content (lostSince). One
// new since has nothing that was green. None changed: no run. A judging
// logs one "changed tests since" line, unless the map run has a problem.
func ChangedTestsSince(mapsfor base.MapsBuilder, kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string) judge.Verdict {
	since := base.For(vcs, l, root, c)
	var tests []string
	for _, f := range since.ChangedBy(vcs, root) {
		if _, err := since.File(root, f); err == nil && l.Classify(f) == lang.Test {
			tests = append(tests, f)
		}
	}
	if len(tests) == 0 {
		return judge.Allow("refactor")
	}
	start := time.Now()
	// A green test edit moves the record and leaves the map behind
	// (base.TestEdited): a test of the last green the map lacks is mapped
	// there first (roborev 1810).
	m, _ := base.Map(kept, root)
	behind := false
	for _, f := range tests {
		was, _ := since.File(root, f)
		named, _ := l.Tests(was)
		for name, src := range named {
			if m.Of.Tests[f].Tests[name] != src {
				behind = true
			}
		}
	}
	var mapMs int64
	if behind {
		mapped := time.Now()
		problem := base.LastGreenMapped(kept, vcs, l, c, root)
		mapMs = time.Since(mapped).Milliseconds()
		if problem != "" {
			return judge.Denied("todd-error", problem)
		}
	}
	v := unchangedSince(mapsfor, kept, vcs, l, c, root, file, content)
	if v.Cause == "test-weakened" {
		v.Reason += " (the tests changed since the last green, in " + strings.Join(tests, ", ") + "): put the tests back there, or go back to the last commit for the production code too"
	}
	c.LogLine("changed tests since", "tests", len(tests), "last_green_mapped", behind, "map_ms", mapMs, "ms", time.Since(start).Milliseconds(), "cause", v.Cause) // the route's cost (#1579)
	return v
}

func ofWith(mapsfor base.MapsBuilder, kept_ testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string, after judge.State, gate func() judge.Verdict) judge.Verdict {
	if after.RemovalTests {
		return removalStep(mapsfor, kept_, vcs, l, c, root, file, content, after)
	}
	pkg := filepath.Dir(file)
	before, cause, problem := beforeResult(kept_, vcs, l, c, root, pkg)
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
		selOf := passingSelectionOf(l, c, root, after)
		return lastGreenRunBy(mapsfor, kept_, vcs, l, c, root, file, content, func(cov lang.CoverageMap) lastGreenRun { return selectionRun{selOf(cov)} })
	case judge.OwnTestsAtLastGreen:
		// The cycle's own tests face the gates below once each fails
		// before the edit and at the last green (#1403).
		if own := ownTestsFailed(vcs, l, c, root, file, content, after.OwnTests); own.Next == judge.Final {
			return own.Verdict
		}
		fallthrough
	case judge.OverImplementedGate:
		// The tests the edit touches are the last green's again: the cycle's
		// production faces the cycle-end gates (#1147), after the tests
		// changed since the last green face it (#1187).
		if v := unchangedSince(mapsfor, kept_, vcs, l, c, root, file, content); v.Verdict != "allow" {
			return v
		}
		return gate()
	}
	kept, problem := testedit.OldTestsKeptIn(l, c, root, file, content)
	switch {
	case problem != "":
		return judge.Denied("todd-error", problem)
	case kept:
		return judge.Allowed("refactor", judge.State{Result: lang.Green})
	}
	production, tested, err := packageKinds(l, root, pkg)
	if err != nil {
		return judge.Denied("todd-error", "todd could not list the package of "+file+" ("+err.Error()+")")
	}
	if !production {
		return testOnlyRefactor(mapsfor, kept_, vcs, l, c, root, file, content)
	}
	if !tested {
		// No tests before the edit: they detected no mutant, none is lost.
		return judge.Allowed("refactor", judge.State{Result: lang.Green})
	}
	funcs, problem := testedit.Covered(mapsfor, vcs, l, c, root, pkg, file, content)
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	if funcs != nil && len(funcs) == 0 {
		return testOnlyRefactor(mapsfor, kept_, vcs, l, c, root, file, content) // what they ran is elsewhere (#484)
	}
	// The tests after the edit first (#185): a mutant they detect is not
	// lost, so only the rest, if any, run before it, each alone (#960).
	// A run of the whole package (nil funcs) goes through it too: it logs why (#1330).
	cov, mapProblem := testrun.UnitsMap(mapsfor.With(vcs).For(l, c), root, nil)
	sel := mutation.NewSelection(l, c, root, mutation.SelectionFacts{Map: cov, File: file, Content: content, MapProblem: mapProblem})
	missed, problem := mutation.SetBy(vcs, l, sel, c, l.ParseSurvivors, root, pkg, map[string]string{file: content}, funcs)
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	// Only the code under inspection (#499, as #493): a mutant missed on a
	// statement line the changed tests never ran, per the map of the tree
	// before the edit, was missed before it too, as the other tests did not
	// change. One on a line no test can run (Q102) stays, so does one whose
	// file can't be read or parsed (no statement lines), and so do all if
	// todd can't build the map, as rerunLost does. ponytail: those lines
	// could go through their standing lines (Q102).
	if len(missed) > 0 {
		if cov, problem := testrun.UnitsMap(mapsfor.With(vcs).For(l, c), root, nil); problem == "" {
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
	// The declarations the edited tests reach (#855): lost ones deny alone.
	gone, caught, problem := declarationsIn(mapsfor, vcs, l, c, root, file, content, []string{pkg})
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	if v := judge.RefactorTests(gone, caught); v.Cause != "refactor" {
		return v
	}
	if len(missed) == 0 {
		return judge.Allowed("refactor", judge.State{Result: lang.Green})
	}
	was, problem := rerunLost(mapsfor, vcs, l, c, root, pkg, missed, missed) // each alone, before the edit (Q89, #960)
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	return judge.RefactorLost(slices.Collect(maps.Keys(missed)), slices.Collect(maps.Keys(was)))
}

// testOnlyRefactor judges a test edit in a package without production code
// (#180): its mutants are in the code the edited tests ran, in other
// packages. A mutant is lost if a test detected it before the edit and none
// does after it.
func testOnlyRefactor(mapsfor base.MapsBuilder, kept_ testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string) judge.Verdict {
	cov, problem := testrun.UnitsMap(mapsfor.With(vcs).For(l, c), root, nil)
	targets, sources := testedit.RanTargets(l, root, cov, file, content)
	pkg, tests := testedit.EditedTests(cov, file, root, l, content)
	ran := covermap.RanBy(cov.Units, pkg, tests) // the code under inspection (#493)
	after := maps.Clone(sources)
	after[file] = content
	var missed []lang.Mutant
	if problem == "" {
		sel := mutation.NewSelection(l, c, root, mutation.SelectionFacts{Map: cov, File: file, Content: content}) // the map above, not one per function (#1325)
		// Pass one through the detection map (#657): the mutated packages'
		// tests are not the edited ones.
		missed, problem = mutation.PassOneMappedBy(kept_, vcs, targets, l, sel, c, root, after, func(m lang.Mutant) bool {
			f := filepath.Clean(m.File)
			return ran[f][mutation.AtStatement(l, []byte(sources[f]), m).Line]
		})
	}
	var by map[lang.Mutant]lang.UnitID
	var before lang.CoverageMap
	if problem == "" {
		before, problem = testrun.UnitsMap(mapsfor.With(vcs).For(l, c), root, sources)
	}
	var detected, kept []lang.Mutant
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
			left, at, problem := mutation.DetectedIn(kept_, vcs, l, c, root, sources, missed, before)
			by = at
			var held []lang.Mutant
			for _, m := range missed {
				if !slices.Contains(left, m) {
					held = append(held, m)
				}
			}
			return held, problem
		}, func(held []lang.Mutant) ([]lang.Mutant, string) {
			return mutation.PassTwo(mapsfor, kept_, vcs, held, l, c, root, after)
		})
	}
	// A catch before the edit counts only once the unit that caught it,
	// run alone, catches it again (#549, Q89).
	if problem == "" {
		kept, problem = mutation.ConfirmLost(vcs, l, c, root, sources, detected, mutation.UnitOf(by))
	}
	// The declarations the edited tests reach there (#855): lost ones deny alone.
	var declGone, declWas map[lang.Mutant]bool
	if problem == "" {
		declGone, declWas, problem = declarationsIn(mapsfor, vcs, l, c, root, file, content, slices.Sorted(maps.Keys(targets)))
	}
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	if v := judge.RefactorTests(declGone, declWas); v.Cause != "refactor" {
		return v
	}
	return judge.RefactorLost(detected, kept)
}

// rerunLost confirms the mutants a test edit lost through todd's own runs on
// root (#410): lost.Gone picks the lost mutants and the package's units from
// the map, and mutation.ConfirmLost reruns them, as mutago counts a timeout
// as a kill. A map todd can't build is its problem: with no tests to run,
// every mutant would stay lost (#960).
func rerunLost(mapsfor base.MapsBuilder, vcs vcs.VCS, l lang.Language, c runner.Config, root, pkg string, missed, was map[lang.Mutant]bool) (map[lang.Mutant]bool, string) {
	cov, problem := testrun.UnitsMap(mapsfor.With(vcs).For(l, c), root, nil)
	if problem != "" {
		return nil, problem
	}
	gone, units := lost.Gone(missed, was, cov, pkg)
	confirmed, problem := mutation.ConfirmLost(vcs, l, c, root, nil, gone, func(lang.Mutant) []lang.Unit { return units })
	kept := map[lang.Mutant]bool{}
	for _, m := range confirmed {
		kept[m] = true
	}
	return kept, problem
}

// packageTests names the tests in the test files of the package in dir
// (relative to root), as they are on disk.
func packageTests(l lang.Language, root, dir string) ([]string, string) {
	entries, err := os.ReadDir(filepath.Join(root, dir))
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

// namedResult runs only the tests of these names in a shadow copy of root,
// through the per-tree store (Q88, #1040).
func namedResult(vcs vcs.VCS, l lang.Language, c runner.Config, root string, names []string) (r lang.Result, cause, problem string) {
	return runner.NamedResult(vcs, l, c, root, nil, names)
}
