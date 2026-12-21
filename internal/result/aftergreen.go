package result

import (
	"os"
	"slices"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// AfterGreen is State's result for a production edit on a tree whose
// tests were green before it (Q91, #548): after the dirty tests, one
// coverage run of the affected units and the map's stale ones says red if
// a unit failed, and stores the map, so the map refresh after it runs
// nothing. The rules are State's: a failed build ends it, a run killed at
// the test timeout is amber, and affected tests that are all gone run
// every test. It has each unit's result of the coverage run (#1000): a
// deny names the tests that failed, a removal the tests it broke.
func AfterGreen(l lang.Language, c runner.Config, root string, files map[string]string) (s judge.State, problem string) {
	shadow, problem := runner.ShadowWith(toddignore.VCS, root, files, runner.VendorOf(l)...)
	if problem != "" {
		return s, problem
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	var stdout []byte
	since := base.Of(toddignore.VCS, l, root)
	dirty := DirtyTests(toddignore.VCS, l, root, since, files)
	// count is a run's result without the pre-existing failures (#561); the
	// dirty run by name runs a failing test named alike elsewhere (#1207).
	// Those that pass plainly at the base count (#1514); a problem there is
	// the check's problem.
	count := func(r lang.Result, cause string, units map[lang.UnitID]bool) (lang.Result, string, string) {
		m, _ := base.Map(root) // none: every failure counts
		return countedRun(r, cause, units, base.Counted(m.Map, DirtyUnits(toddignore.VCS, l, root, since, files, m.Map), base.Touched(toddignore.VCS, root, since, m, files), units), atBase(toddignore.VCS, l, c, root, since), rerunIn(l, c, shadow))
	}
	var dirtyRan map[lang.UnitID]bool
	s.Result, s.Cause, dirtyRan, stdout = runner.Dirty(toddignore.VCS, l, c, files, shadow, dirty)
	runner.LogFailures(l, c.Exec, stdout)
	var counting string
	if s.Result, s.Cause, counting = count(s.Result, s.Cause, dirtyRan); counting != "" {
		return s, counting
	}
	if s.Result == lang.Red || s.Cause == "compile-error" {
		return s, ""
	}
	runs := []judge.Run{{Result: s.Result, Cause: s.Cause}}
	units := affectedUnits(toddignore.VCS, l, c, root, shadow)
	_, ran, timedOut, failed := runner.CoverageRun(toddignore.VCS, l, c, root, files, units, units == nil)
	switch {
	case timedOut:
		runs = append(runs, judge.Run{Result: lang.Amber, Cause: "timeout"})
	case failed != "":
		// The plain run tells a build failure, as on red (#990, #1023).
		r, cause, results, _, _ := runner.UnitsIn(toddignore.VCS, l, c, root, files, shadow, units)
		if cause != "compile-error" {
			return s, failed
		}
		s.Units = results
		runs = append(runs, judge.Run{Result: r, Cause: cause})
	case len(units) > 0 && !slices.ContainsFunc(ran, func(u lang.Unit) bool { return slices.ContainsFunc(units, same(u)) }):
		// None of them is left (#277): all tests say whether the project has
		// any, and the plain run's results name the tests that failed (#1000).
		var r lang.Result
		var cause string
		r, cause, s.Units, _, problem = runner.UnitsIn(toddignore.VCS, l, c, root, files, shadow, nil)
		runs = append(runs, judge.Run{Result: r, Cause: cause})
	default:
		// A unit can fail under coverage yet pass plainly (#118): settle
		// re-runs the failed units plainly, as coverageResult does.
		var r lang.Result
		var cause string
		var results map[lang.UnitID]bool
		r, cause, results, problem = settle(toddignore.VCS, l, c, root, files, shadow, ran)
		s.Units = results
		runs = append(runs, judge.Run{Result: r, Cause: cause})
	}
	last := &runs[len(runs)-1]
	if last.Result, last.Cause, counting = count(last.Result, last.Cause, s.Units); counting != "" {
		return s, counting
	}
	s.Result, s.Cause = judge.Settle(runs)
	return s, problem
}

// same says whether the affected unit v counts as run by u, a unit the
// coverage run reported. A unit matches its own test; a whole-package affected
// unit (Test "") matches any test of its package (#1071), so the run need not
// fall back to every test (#277) when it reported a test of that package.
func same(u lang.Unit) func(lang.Unit) bool {
	return func(v lang.Unit) bool {
		return v.Package == u.Package && (v.Test == u.Test || v.Test == "")
	}
}
