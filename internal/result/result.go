// Package result is the test result of a project's tree before an edit, or
// with an edit's files set, run in a shadow copy (Q59, ADR 0007).
package result

import (
	"errors"
	"maps"
	"os"
	"slices"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testedit"
	"github.com/s0enke/todd/internal/vcs"
)

// BeforeOf is the test result of root before an edit that sets files. A
// clean tree has the last commit's code (docs may differ, #294), and
// committed counts as green (Q57): once its coverage map is built with no
// failed unit, it is green without a run (#193). The before-state touches
// files as the after-state does, so a pre-existing failure the edit touches
// counts on both sides of its transition (#561).
func BeforeOf(vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string) (judge.State, string) {
	// HEAD, not c.Base: the map a clean tree saves is HEAD's (#557), until
	// the last green's record replaces it (#554).
	if cycle.CodeClean(l, root, "HEAD") {
		m, timedOut := HeadMap(vcs, l, c, root)
		if timedOut {
			return judge.State{Result: lang.Amber, Cause: "timeout"}, "" // running the tests again would only time out again
		}
		if covcache.Green(m) { // a problem comes with an empty map: not green
			return judge.State{Result: lang.Green}, ""
		}
	}
	return stateTouching(vcs, l, c, root, nil, files, false, nil, nil)
}

// HeadMap builds the coverage map of root's tree and saves it as the map of
// HEAD, the tree root holds. A problem comes with an empty map, none saved.
func HeadMap(vcs vcs.VCS, l lang.Language, c runner.Config, root string) (m lang.CoverageMap, timedOut bool) {
	m, timedOut, problem := runner.CoverageMap(vcs, l, c, root, nil)
	if timedOut {
		return m, true
	}
	if cached, ok := covcache.Load(root); ok && problem == "" {
		if shadow, err := runner.ShadowCopy(vcs, root, runner.VendorOf(l)...); err == nil {
			cached.Deps, cached.TestPackages = packageDeps(l, c, shadow) // HEAD's, for import changes (Q66)
			_ = os.RemoveAll(shadow)
		}
		_ = covcache.SaveHead(root, cached) // the clean tree's map is HEAD's (#194)
	}
	return m, false
}

// State is Of with whether each unit that ran passed. With
// affected, red dirty tests do not end the runs: the affected tests run
// too, so a production edit on red sees each test it breaks (Q67).
func State(vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string, affected bool) (s judge.State, problem string) {
	return StateThen(vcs, l, c, root, files, affected, nil)
}

// StateThen is State that calls then, if not nil, after a dirty run that
// did not end amber, before a later run reads the coverage map: a test
// edit's refresh of HEAD's map (#621, Q103). ponytail: a dirty run amber
// from a panic or timeout skips it even if the affected run then settles
// red or green; the next check on a clean tree refreshes it.
func StateThen(vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string, affected bool, then func()) (s judge.State, problem string) {
	return stateThen(vcs, l, c, root, files, affected, then, nil)
}

// StateUnless is State of a production edit on a red or amber tree,
// affected tests included, that ends at a dirty run whose build failed when
// stop, given that state, says so (#1132, #606).
func StateUnless(vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string, stop func(judge.State) bool) (judge.State, string) {
	return stateThen(vcs, l, c, root, files, true, nil, stop)
}

func stateThen(vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string, affected bool, then func(), stop func(judge.State) bool) (s judge.State, problem string) {
	return stateTouching(vcs, l, c, root, files, nil, affected, then, stop)
}

// stateTouching is stateThen whose check touches the files of touch too,
// without them in the tree it runs: the edit a before-state is of (#561).
func stateTouching(vcs vcs.VCS, l lang.Language, c runner.Config, root string, files, touch map[string]string, affected bool, then func(), stop func(judge.State) bool) (s judge.State, problem string) {
	shadow, problem := runner.ShadowWith(vcs, root, files, runner.VendorOf(l)...)
	if problem != "" {
		return s, problem
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	since := base.For(vcs, l, root, c) // the last green (Q86, #559), else T0 (#560)
	dirty := DirtyTests(vcs, l, root, since, files)
	edit := map[string]string{}
	maps.Copy(edit, files)
	maps.Copy(edit, touch)
	// count is a run's result without the pre-existing failures (#561), by
	// the map then leaves, less those that pass plainly at the base (#1514);
	// a problem there is the check's problem.
	count := func(r lang.Result, cause string, units map[lang.UnitID]bool) (lang.Result, string, string) {
		m, _ := base.Map(root) // none: every failure counts
		return countedRun(r, cause, units, base.Counted(m.Map, DirtyUnits(vcs, l, root, since, files, m.Map), base.Touched(vcs, root, since, m, edit), units), atBase(vcs, l, c, root, since), rerunIn(l, c, shadow))
	}
	var stdout []byte
	s.Result, s.Cause, s.Units, stdout = runner.Dirty(vcs, l, c, files, shadow, dirty)
	runner.LogFailures(l, c.Exec, stdout)
	s.Dirty = map[lang.UnitID]bool{}
	for u := range s.Units {
		s.Dirty[u] = true
	}
	if then != nil && s.Result != lang.Amber {
		then()
	}
	var counting string
	if s.Result == lang.Red && !affected || s.Result == lang.Green && TestOnly(vcs, l, root, since, files) {
		s, problem = helpersRun(vcs, l, c, root, since, files, shadow, s)
		if s.Result, s.Cause, counting = count(s.Result, s.Cause, s.Units); counting != "" { // the dirty run's units are dirty: they count
			return s, counting
		}
		return s, problem
	}
	r, cause, counting := count(s.Result, s.Cause, s.Units) // the dirty run by name runs a failing test named alike elsewhere (#1207)
	if counting != "" {
		return s, counting
	}
	runs := []judge.Run{{Result: r, Cause: cause, Final: r == lang.Red}}
	// A failed build is final (#197): no further test turns it red or green.
	// With affected the affected tests still run, so a test the edit breaks
	// in another package is seen (#222).
	if s.Cause == "compile-error" {
		runs[0].Final = true
		if !affected || stop != nil && stop(s) {
			return s, ""
		}
	}
	var ch choice
	if affected {
		if ch, problem = choose(vcs, l, c, root, files); problem != "" {
			return s, problem
		}
		defer func() { _ = os.RemoveAll(ch.dir) }()
	} else {
		ch.units = affectedUnits(vcs, l, c, root, shadow)
	}
	units := ch.units
	switch {
	case units != nil && len(units) == 0:
		runs = append(runs, judge.Run{Result: lang.Green}) // no affected test (#194)
	case affected:
		ran, timedOut, failed := chosenRun(vcs, l, c, root, files, ch)
		var r lang.Result
		var cause string
		var results map[lang.UnitID]bool
		r, cause, results, problem = ranResult(vcs, l, c, root, files, shadow, units, ran, timedOut, failed)
		if r, cause, counting = count(r, cause, results); counting != "" {
			return s, counting
		}
		maps.Copy(s.Units, results)
		runs = append(runs, judge.Run{Result: r, Cause: cause})
	default:
		var r lang.Result
		var cause string
		var results map[lang.UnitID]bool
		r, cause, results, _, problem = runner.UnitsIn(vcs, l, c, root, files, shadow, units)
		if units != nil && cause == "zero-tests" {
			// None of them is left, e.g. a package's last test deleted (#277):
			// all tests say whether the project has any.
			r, cause, results, _, problem = runner.UnitsIn(vcs, l, c, root, files, shadow, nil)
		}
		if r, cause, counting = count(r, cause, results); counting != "" {
			return s, counting
		}
		maps.Copy(s.Units, results)
		runs = append(runs, judge.Run{Result: r, Cause: cause})
	}
	s.Result, s.Cause = judge.Settle(runs)
	return s, problem
}

// coverageResult is the affected run of a production edit on a red tree:
// one coverage run of units (every unit if nil) that refreshes the map too,
// as on green (Q91, #990). Each unit it ran says whether it passed, so Q67
// sees a test the edit breaks. A run killed at the test timeout is amber.
// The plain run still tells what coverage cannot: a run that fails, e.g. on
// a build failure here or elsewhere (#221, #222), runs units plainly;
// failed units run again plainly for the result, as a panic (amber) reads
// as a failure; if none of units ran (or none at all), every test runs
// (#277).
func coverageResult(vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string, shadow string, units []lang.Unit) (r lang.Result, cause string, results map[lang.UnitID]bool, problem string) {
	ran, timedOut, problem := coverageRun(vcs, l, c, root, files, units)
	return ranResult(vcs, l, c, root, files, shadow, units, ran, timedOut, problem)
}

// ranResult is coverageResult from its coverage run of units: the units it
// ran, whether it was killed at the test timeout, and its problem.
func ranResult(vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string, shadow string, units, ran []lang.Unit, timedOut bool, failed string) (r lang.Result, cause string, results map[lang.UnitID]bool, problem string) {
	switch {
	case timedOut:
		return lang.Amber, "timeout", nil, ""
	case failed != "":
		r, cause, results, _, problem = runner.UnitsIn(vcs, l, c, root, files, shadow, units)
		return r, cause, results, problem
	case !slices.ContainsFunc(ran, func(u lang.Unit) bool { return units == nil || slices.ContainsFunc(units, same(u)) }):
		r, cause, results, _, problem = runner.UnitsIn(vcs, l, c, root, files, shadow, nil)
		return r, cause, results, problem
	}
	return settle(vcs, l, c, root, files, shadow, ran)
}

// settle is a coverage run's result from the units it ran: the result of
// each, green if none failed, else the failed units re-run plainly, since a
// unit can fail under coverage yet pass plainly (#118).
func settle(vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string, shadow string, ran []lang.Unit) (r lang.Result, cause string, results map[lang.UnitID]bool, problem string) {
	results = map[lang.UnitID]bool{}
	var failed []lang.Unit
	for _, u := range ran {
		results[lang.UnitID{u.Package, u.Test}] = !u.Failed
		if u.Failed {
			failed = append(failed, u)
		}
	}
	if len(failed) == 0 {
		return lang.Green, "", results, ""
	}
	var rerun map[lang.UnitID]bool
	r, cause, rerun, _, problem = runner.UnitsIn(vcs, l, c, root, files, shadow, failed)
	maps.Copy(results, rerun) // the plain result is a unit's truth (#118)
	return r, cause, results, problem
}

// Of runs the tests in a shadow copy of root, with files (relative
// path -> content) set. The project is never changed. Only green needs every
// test (Q59): red from the dirty tests is the answer.
func Of(vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string) (r lang.Result, cause, problem string) {
	s, problem := State(vcs, l, c, root, files, false)
	return s.Result, s.Cause, problem
}

// DirtyTests names the tests in every test file that differs from b
// or is new (Q59), with files (relative path -> content) set; only test
// files, as l classifies them, name tests (#966): DirtyUnits' names.
func DirtyTests(vcs vcs.VCS, l lang.Language, root string, b cycle.Base, files map[string]string) []string {
	var names []string
	for _, u := range DirtyUnits(vcs, l, root, b, files, lang.CoverageMap{}) {
		names = append(names, u[1])
	}
	return names
}

// DirtyUnits are DirtyTests with each test's package (#1207),
// testedit.PackageOf the test's file.
func DirtyUnits(vcs vcs.VCS, l lang.Language, root string, b cycle.Base, files map[string]string, m lang.CoverageMap) []lang.UnitID {
	changed := cycle.ChangedSince(vcs, l, root, b, lang.Test)
	for f, content := range files {
		if l.Classify(f) == lang.Test {
			changed[f] = content
		}
	}
	var units []lang.UnitID
	for f, content := range changed {
		tests, _ := l.Tests([]byte(content)) // unreadable: it does not build either
		for name := range tests {
			units = append(units, lang.UnitID{testedit.PackageOf(m, f), name})
		}
	}
	return units
}

// TestOnly: no production file differs from b, with files set. Then
// the dirty tests are the affected tests (ADR 0007, #187).
func TestOnly(vcs vcs.VCS, l lang.Language, root string, b cycle.Base, files map[string]string) bool {
	for f := range files {
		if l.Classify(f) == lang.Production {
			return false
		}
	}
	return len(cycle.ChangedSince(vcs, l, root, b, lang.Production)) == 0
}

// affectedUnits are covcache.AffectedWith for the code in shadow against the
// map of root's last green, else HEAD's (base.Map: ADR 0007, Q66, #559);
// empty for none, nil for all: no map, shadow unreadable, or no usable map
// or package list.
func affectedUnits(vcs vcs.VCS, l lang.Language, c runner.Config, root, shadow string) []lang.Unit {
	if cached, ok := base.Map(root); ok {
		_, affected := affectedIn(vcs, l, c, root, shadow, listing(l, c, shadow))
		return affected(cached)
	}
	return nil
}

// affectedIn gives now, the tree of dir, a copy of root, and affected: the
// units of a map that the code in dir may affect against the map's own
// tree, empty for none, nil for all. list is dir's listing.
func affectedIn(vcs vcs.VCS, l lang.Language, c runner.Config, root, dir string, list func() ([]byte, error)) (now covcache.Tree, affected func(covcache.Cache) []lang.Unit) {
	now, err := mapTree(vcs, l, c, root, dir)
	return now, func(m covcache.Cache) []lang.Unit {
		if err == nil {
			return covcache.AffectedWith(m, now, dir, runner.Standing(vcs, l, c, dir, nil), runner.Conversions(vcs, l, c, dir, nil), func() (map[string][]string, map[string][]string) { return splitDeps(l, list) }) // dir holds the edit: an unseen file through standing lines (#920)
		}
		return nil
	}
}

// mapTree is shadow's tree as a coverage map of root sees it: its files
// and what its tests run in (#967, #1786), as a coverage run records them.
func mapTree(vcs vcs.VCS, l lang.Language, c runner.Config, root, shadow string) (covcache.Tree, error) {
	now, err := covcache.Scan(vcs, shadow, l)
	now.Environment = runner.MapEnvironment(l, c, root) // another environment's map is stale
	return now, err
}

// packageDeps is the adapter's dependency tree of the project in dir and,
// for a lang.TestPackager, its test packages (#629), from one listing; nil
// if it cannot be listed.
func packageDeps(l lang.Language, c runner.Config, dir string) (map[string][]string, []string) {
	return packagesOf(l, listing(l, c, dir))
}

// packagesOf is packageDeps from list, a listing of the project.
func packagesOf(l lang.Language, list func() ([]byte, error)) (map[string][]string, []string) {
	stdout, err := list()
	deps, perr := l.ParseDeps(stdout)
	if err != nil || perr != nil {
		return nil, nil
	}
	t, ok := l.(lang.TestPackager)
	if !ok {
		return deps, nil
	}
	dirs, _ := t.ParseTestPackages(stdout) // the stream ParseDeps read: none if it does not parse
	return deps, dirs
}

// splitDeps is the dependency tree of packagesOf and, from the same list,
// what each package's own build links, for a lang.BuildDeps adapter (#716);
// for another, the test deps stand for both. nil, nil if either cannot be
// listed.
func splitDeps(l lang.Language, list func() ([]byte, error)) (test, build map[string][]string) {
	stdout, err := list()
	test, perr := l.ParseDeps(stdout)
	if err != nil || perr != nil {
		return nil, nil
	}
	b, ok := l.(lang.BuildDeps)
	if !ok {
		return test, test
	}
	build, err = b.ParseBuildDeps(stdout)
	if err != nil {
		return nil, nil
	}
	return test, build
}

// helpersRun is s, the dirty run of a test edit, with the run of each
// package its edit changes more than tests in (#755, Q59): as the map of
// the last green, else HEAD's, says (covcache.StaleThrough), or without one (all),
// the packages of the dirty tests if an edited file's other declarations
// differ from b, the base the dirty tests are found against. A red dirty
// run stays red. s for an edit that is no test edit.
func helpersRun(vcs vcs.VCS, l lang.Language, c runner.Config, root string, b cycle.Base, files map[string]string, shadow string, s judge.State) (judge.State, string) {
	for f := range files {
		if l.Classify(f) != lang.Test {
			return s, ""
		}
	}
	whole := map[string]bool{}
	head, _ := base.Map(root)                  // none: StaleThrough says all
	now, _ := mapTree(vcs, l, c, root, shadow) // ShadowWith just read each file of it
	// an unseen file through standing lines (#920)
	stale, all := covcache.StaleThrough(head, now, shadow, runner.Standing(vcs, l, c, root, files))
	if all {
		for f, content := range files {
			old, _ := b.File(root, f) // a new file: none
			was, err1 := l.NonTests(old)
			is, err2 := l.NonTests([]byte(content))
			if was != is || errors.Join(err1, err2) != nil {
				for u := range s.Units {
					whole[u[0]] = true
				}
			}
		}
	} else {
		for _, u := range stale {
			if u.Test == "" {
				whole[u.Package] = true
			}
		}
	}
	if len(whole) == 0 {
		return s, ""
	}
	var units []lang.Unit
	for _, pkg := range slices.Sorted(maps.Keys(whole)) {
		units = append(units, lang.Unit{Package: pkg})
	}
	r, cause, results, _, problem := runner.UnitsIn(vcs, l, c, root, files, shadow, units)
	maps.Copy(s.Units, results)
	if s.Result != lang.Red {
		s.Result, s.Cause = r, cause
	}
	return s, problem
}
