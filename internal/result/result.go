// Package result is the test result of a project's tree before an edit, or
// with an edit's files set, run in a shadow copy (Q59, ADR 0007).
package result

import (
	"errors"
	"maps"
	"os"
	"slices"
	"sync"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/staleness"
	"github.com/s0enke/todd/internal/testedit"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/vcs"
)

// BeforeOf is the test result of root before an edit that sets files. A
// clean tree has the last commit's code (docs may differ, #294), and
// committed counts as green (Q57): once its coverage map is built with no
// failed unit, it is green without a run (#193). The before-state touches
// files as the after-state does, so a pre-existing failure the edit touches
// counts on both sides of its transition (#561).
func BeforeOf(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string) (judge.State, string) {
	// HEAD, not c.Base: the map a clean tree saves is HEAD's (#557), until
	// the last green's record replaces it (#554).
	if cycle.CodeClean(vcs, l, root, "HEAD") {
		m, timedOut := HeadMap(kept, vcs, l, c, root)
		if timedOut {
			return judge.State{Result: lang.Amber, Cause: "timeout"}, "" // running the tests again would only time out again
		}
		if covermap.Green(m) { // a problem comes with an empty map: not green
			base.EnsureMap(kept, vcs, l, c, root)
			return judge.State{Result: lang.Green}, ""
		}
	}
	base.EnsureMap(kept, vcs, l, c, root) // the check's readers of the last green's map come after it (#1422)
	return stateTouching(kept, vcs, l, c, root, nil, files, false, nil, nil)
}

// HeadMap builds the coverage map of root's tree and saves it as the map of
// HEAD, the tree root holds. A problem comes with an empty map, none saved.
func HeadMap(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root string) (m lang.CoverageMap, timedOut bool) {
	a, now := runwire.MapOf(kept, vcs, l, c, testrun.MapQ{Root: root}) // now: HEAD's tree
	m = a.Map
	if a.TimedOut {
		return m, true
	}
	if a.Problem == "" {
		keptMap, _ := kept.Of(root, now) // the run kept the edges with its map (#2233), if the store let it (#2080)
		head := covermap.Taken{Tree: now, Map: m, Edges: keptMap.Edges, Orders: keptMap.Orders}
		if shadow, err := runner.ShadowCopy(vcs, root, runner.VendorOf(l)...); err == nil {
			head.Deps, head.TestPackages = depsListed(l, func() ([]byte, int, bool, error) { return c.List(shadow, l.DepsCommand()) }) // HEAD's, for import changes (Q66)
			_ = os.RemoveAll(shadow)
		}
		_ = kept.SaveHead(root, head) // the clean tree's map is HEAD's (#194)
	}
	return m, false
}

// State is Of with whether each unit that ran passed. With
// affected, red dirty tests do not end the runs: the affected tests run
// too, so a production edit on red sees each test it breaks (Q67).
func State(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string, affected bool) (s judge.State, problem string) {
	return StateThen(kept, vcs, l, c, root, files, affected, nil)
}

// StateThen is State that calls then, if not nil, after a dirty run that
// did not end amber, before a later run reads the coverage map: a test
// edit's refresh of HEAD's map (#621, Q103). A red dirty run that no later
// run can change is the answer at once: then is not called (redSettles,
// Q181). ponytail: a dirty run amber from a panic or timeout skips it even if
// the affected run then settles red or green; the next check on a clean tree
// refreshes it.
func StateThen(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string, affected bool, then func()) (s judge.State, problem string) {
	return stateThen(kept, vcs, l, c, root, files, affected, then, nil)
}

// StateUnless is State of a production edit on a red or amber tree,
// affected tests included, that ends at a dirty run whose build failed when
// stop, given that state, says so (#1132, #606).
func StateUnless(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string, stop func(judge.State) bool) (judge.State, string) {
	return stateThen(kept, vcs, l, c, root, files, true, nil, stop)
}

func stateThen(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string, affected bool, then func(), stop func(judge.State) bool) (s judge.State, problem string) {
	return stateTouching(kept, vcs, l, c, root, files, nil, affected, then, stop)
}

// stateTouching is stateThen whose check touches the files of touch too,
// without them in the tree it runs: the edit a before-state is of (#561).
func stateTouching(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root string, files, touch map[string]string, affected bool, then func(), stop func(judge.State) bool) (s judge.State, problem string) {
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
		m, _ := base.Map(kept, l, c, root) // none: every failure counts
		return countedRun(r, cause, units, base.Counted(m.Map, DirtyUnits(vcs, l, root, since, files, m.Map), base.Touched(vcs, root, since, m, edit), units), atBase(vcs, l, c, root, since), rerunIn(l, c, shadow))
	}
	s = dirtyRun(vcs, l, c, files, shadow, dirty)
	settled := refreshed(then, s, func() bool { return redSettles(kept, vcs, l, c, root, shadow) })
	var counting string
	if s.Result == lang.Red && !affected || s.Result == lang.Green && TestOnly(vcs, l, root, since, files) {
		if settled {
			c.Emit(domainevent.CheckStoppedAtRed{})
		} else {
			s, problem = helpersRun(kept, vcs, l, c, root, since, files, shadow, s)
		}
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
		if ch, problem = choose(kept, vcs, l, c, root, files); problem != "" {
			return s, problem
		}
		defer func() { _ = os.RemoveAll(ch.dir) }()
	} else {
		m, _ := base.Map(kept, l, c, root) // none: every unit
		if ch.units, problem = unitsAffected(kept, vcs, l, c, root, shadow); problem != "" {
			return s, problem
		}
		if ch.units, problem = runnableUnits(l, c, shadow, m.Map.Packages, ch.units); problem != "" {
			return s, problem
		}
	}
	ch.units = orEveryUnit(vcs, l, root, since, files, s.Cause, ch.units)
	units := ch.units
	switch {
	case units != nil && len(units) == 0:
		runs = append(runs, judge.Run{Result: lang.Green}) // no affected test (#194)
	case affected:
		ran, timedOut, failed := chosenRun(kept, vcs, l, c, root, files, ch)
		var r lang.Result
		var cause string
		var results map[lang.UnitID]bool
		r, cause, results, problem = coverageResult(vcs, l, c, root, files, shadow, units, ran, timedOut, failed)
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

// dirtyRun is the state after the run of the dirty tests.
func dirtyRun(vcs vcs.VCS, l lang.Language, c runner.Config, files map[string]string, shadow string, dirty []string) (s judge.State) {
	s.Result, s.Cause, s.Units = runner.DirtyRun(vcs, l, c, files, shadow, dirty)
	s.Dirty = map[lang.UnitID]bool{}
	for u := range s.Units {
		s.Dirty[u] = true
	}
	return s
}

// refreshed calls then, if not nil, unless s, the dirty run, ended amber. If
// s is red and settles says that no later run can change that, it does not
// call then: s is settled (#2361).
func refreshed(then func(), s judge.State, settles func() bool) (settled bool) {
	if then == nil || s.Result == lang.Amber {
		return false
	}
	if s.Result == lang.Red && settles() {
		return true
	}
	then()
	return false
}

// redSettles says whether a red dirty run is the state after a test edit's
// check (#2361): the tree in shadow leaves no package to run as a whole
// since the last green. Without the map of the last green, or at a
// checkpoint (no T0), it says no.
func redSettles(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root, shadow string) bool {
	green, ok := base.Map(kept, l, c, root)
	if !ok || !c.T0 {
		return false
	}
	now, sure := staleness.ScanSince(vcs, shadow, l, green.Tree)
	return sure && staleness.RunsNoneWhole(green, now, shadow)
}

// orEveryUnit is units, or nil (every unit) if the dirty run found no test,
// units is empty and a test file changed since the last green.
func orEveryUnit(vcs vcs.VCS, l lang.Language, root string, since cycle.Base, files map[string]string, cause string, units []lang.Unit) []lang.Unit {
	if cause == "zero-tests" && len(units) == 0 {
		changed := !base.TestsSame(vcs, l, since, root) // a deleted one too
		for f := range files {
			changed = changed || l.Classify(f) == lang.Test
		}
		if changed {
			return nil // no build has the changed tests now (#2201): all tests say whether the project has any (#277)
		}
	}
	return units
}

// coverageResult is the result of a production edit on a red tree from its
// coverage run of units (every unit if nil), which refreshes the map too, as
// on green (Q91, #990): ran, timedOut and failed are the units it ran,
// whether it was killed at the test timeout, and its problem. Each unit it
// ran says whether it passed, so Q67 sees a test the edit breaks. A run
// killed at the test timeout is amber. The plain run still tells what
// coverage cannot: a run that fails, e.g. on a build failure here or
// elsewhere (#221, #222), runs units plainly; failed units run again plainly
// for the result, as a panic (amber) reads as a failure; if none of units
// ran (or none at all), every test runs (#277).
func coverageResult(vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string, shadow string, units, ran []lang.Unit, timedOut bool, failed string) (r lang.Result, cause string, results map[lang.UnitID]bool, problem string) {
	switch {
	case timedOut:
		return lang.Amber, "timeout", nil, ""
	case failed != "":
		r, cause, results, _, problem = runner.UnitsIn(vcs, l, c, root, files, shadow, units)
		return r, cause, results, problem
	case !slices.ContainsFunc(ran, func(u lang.Unit) bool {
		return units == nil || slices.ContainsFunc(units, func(a lang.Unit) bool { return covermap.Covers(a, u) })
	}):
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
func Of(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string) (r lang.Result, cause, problem string) {
	s, problem := State(kept, vcs, l, c, root, files, false)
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

// unitsAffected are staleness.AffectedWith for the code in shadow against the
// map base.Map gives for root (ADR 0007, Q66, #559, #1422); empty for none,
// nil for all: no map, shadow unreadable, or no usable map or package list.
// A problem: no answer for the bindings of shadow (Q168).
func unitsAffected(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root, shadow string) ([]lang.Unit, string) {
	keptMap, ok := base.Map(kept, l, c, root)
	if !ok {
		return nil, ""
	}
	affected, _, problem := affectedIn(kept, vcs, l, c, root, shadow)
	if problem != "" {
		return nil, problem
	}
	return affected(keptMap), ""
}

// affectedIn gives the units of a map that the code in dir, a copy of
// root, may affect against the map's own tree: empty for none, nil for all.
// The maps share one package listing, also if it fails (#1768). now is the
// tree of dir that they are held against. With a problem there is no answer
// for the bindings of dir (Q168), and no function.
func affectedIn(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root, dir string) (affected func(covermap.Taken) []lang.Unit, now covermap.Tree, problem string) {
	now, unbound, err := mapTree(kept, vcs, l, c, root, dir)
	if unbound != "" {
		return nil, now, unbound
	}
	deps := sync.OnceValues(func() (test, build map[string][]string) { return splitDeps(l, c, dir) })
	return func(m covermap.Taken) []lang.Unit {
		if err == nil {
			return staleness.AffectedWith(m, now, dir, runner.Standing(vcs, l, c, dir, nil), runner.Conversions(vcs, l, c, dir, nil), deps) // dir holds the edit: an unseen file through standing lines (#920)
		}
		return nil
	}, now, ""
}

// mapTree is shadow's tree as a coverage map of root sees it: its files, the
// bindings of its code (#2232) and what its tests run in (#967, #1786), as a
// coverage run records them. unbound is the problem of a tree without an
// answer for the bindings (Q168); err is a file that todd cannot read or
// parse, such as one below testdata, with no bindings asked for.
func mapTree(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root, shadow string) (now covermap.Tree, unbound string, err error) {
	now, err = staleness.Scan(vcs, shadow, l)
	now.Environment = runner.MapEnvironment(l, c, root) // another environment's map is stale
	if err != nil {
		return now, "", err
	}
	b, berr := runner.BindingsOf(kept, vcs, l, c, root, shadow, now) // shadow holds the edit
	if berr != nil {
		return now, "todd could not read the bindings of the code (" + berr.Error() + ")", nil
	}
	now.Bindings = b
	return now, "", nil
}

// splitDeps is the dependency tree of the project in dir and, from the same
// run, what each package's own build links, for a lang.BuildDeps adapter
// (#716); for another, the test deps stand for both. nil, nil if either
// cannot be listed.
func splitDeps(l lang.Language, c runner.Config, dir string) (test, build map[string][]string) {
	stdout, exit, timedOut, err := c.List(dir, l.DepsCommand())
	test, perr := l.ParseDeps(stdout)
	if err != nil || exit != 0 || timedOut || perr != nil {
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
// package its edit changes more than tests in (#755, Q59): as the map
// base.Map gives says (staleness.StaleThrough), or without one or beside a
// file that todd cannot read or parse (all), the packages of the dirty tests if an edited file's other declarations
// differ from b, the base the dirty tests are found against. If a data file
// changed since the map, it runs the other stale tests too, among them the
// file's readers; without an answer from StaleThrough, the readers alone
// (#1528). A red dirty run stays red: only the whole packages run beside it.
// s for an edit that is no test edit.
func helpersRun(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root string, b cycle.Base, files map[string]string, shadow string, s judge.State) (judge.State, string) {
	for f := range files {
		if l.Classify(f) != lang.Test {
			return s, ""
		}
	}
	whole := map[string]bool{}
	head, _ := base.Map(kept, l, c, root) // none: StaleThrough says all
	now, unbound, err := mapTree(kept, vcs, l, c, root, shadow)
	if unbound != "" {
		return s, unbound
	}
	var stale []lang.Unit
	all := err != nil // a part of the tree, without bindings: the map cannot say (#2232)
	if !all {
		head.Map = covermap.Forget(head.Map, staleness.Gone(head, now))
		// an unseen file through standing lines (#920)
		stale, all = staleness.StaleThrough(head, now, shadow, runner.Standing(vcs, l, c, root, files))
	}
	if all {
		for u := range staleness.Rereads(head, now) { // the map still knows these (#1528)
			stale = append(stale, lang.Unit{Package: u[0], Test: u[1]})
		}
		for f, content := range files {
			old, _ := b.File(vcs, root, f) // a new file: none
			was, err1 := l.NonTests(old)
			is, err2 := l.NonTests([]byte(content))
			if was != is || errors.Join(err1, err2) != nil {
				for u := range s.Units {
					whole[u[0]] = true
				}
			}
		}
	}
	data := s.Result != lang.Red && len(staleness.ChangedData(head.Tree, now)) > 0 // red stays red without them
	units := slices.DeleteFunc(stale, func(u lang.Unit) bool {
		_, ran := s.Units[lang.UnitID{u.Package, u.Test}] // the dirty run has its result
		return u.Test != "" && (ran || !data)
	})
	for _, pkg := range slices.Sorted(maps.Keys(whole)) {
		units = append(units, lang.Unit{Package: pkg})
	}
	if len(units) == 0 {
		return s, ""
	}
	units, problem := runnableUnits(l, c, shadow, head.Map.Packages, units)
	if problem != "" || units != nil && len(units) == 0 { // nil is every test
		return s, problem
	}
	r, cause, results, _, problem := runner.UnitsIn(vcs, l, c, root, files, shadow, units)
	if cause == "zero-tests" && s.Result != lang.Red { // none of them is there, or a package failed before its tests: all tests say which (#1528)
		r, cause, results, _, problem = runner.UnitsIn(vcs, l, c, root, files, shadow, nil)
	}
	maps.Copy(s.Units, results)
	if s.Result != lang.Red {
		s.Result, s.Cause = r, cause
	}
	return s, problem
}
