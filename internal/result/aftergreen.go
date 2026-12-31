package result

import (
	"maps"
	"os"
	"slices"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/vcs"
)

// AfterGreen is State's result for a production edit on a tree whose
// tests were green before it (Q91, #548): after the dirty tests, one
// coverage run of the affected units and the map's stale ones says red if
// a unit failed, and stores the map, so the map refresh after it runs
// nothing. The rules are State's: a failed build ends it, a run killed at
// the test timeout is amber, and affected tests that are all gone run
// every test. It has each unit's result of the coverage run (#1000), and
// of red dirty tests (#1890): a deny names the tests that failed, a
// removal the tests it broke. Red dirty tests are red only once the
// coverage run gave its results too: a red with a broken test unknown
// would allow a removal that broke it.
func AfterGreen(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string) (s judge.State, problem string) {
	shadow, problem := runner.ShadowWith(vcs, root, files, runner.VendorOf(l)...)
	if problem != "" {
		return s, problem
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	since := base.Of(vcs, l, root)
	dirty := DirtyTests(vcs, l, root, since, files)
	// count is a run's result without the pre-existing failures (#561); the
	// dirty run by name runs a failing test named alike elsewhere (#1207).
	// Those that pass plainly at the base count (#1514); a problem there is
	// the check's problem.
	count := func(r lang.Result, cause string, units map[lang.UnitID]bool) (lang.Result, string, string) {
		m, _ := base.Map(kept, l, c, root) // none: every failure counts
		return countedRun(r, cause, units, base.Counted(m.Map, DirtyUnits(vcs, l, root, since, files, m.Map), base.Touched(vcs, root, since, m, files), units), atBase(vcs, l, c, root, since), rerunIn(l, c, shadow))
	}
	var dirtyRan map[lang.UnitID]bool
	s.Result, s.Cause, dirtyRan = runner.DirtyRun(vcs, l, c, files, shadow, dirty)
	var counting string
	if s.Result, s.Cause, counting = count(s.Result, s.Cause, dirtyRan); counting != "" {
		return s, counting
	}
	// A red with a cause is a failure no unit carries (lang.Language's
	// Parse): with units it would allow a removal beside that failure.
	if s.Cause == "compile-error" || s.Result == lang.Red && s.Cause != "" {
		return s, ""
	}
	runs := []judge.Run{{Result: s.Result, Cause: s.Cause}}
	ch, problem := choose(kept, vcs, l, c, root, files)
	if problem != "" {
		return s, problem
	}
	defer func() { _ = os.RemoveAll(ch.dir) }()
	units := ch.units
	ran, timedOut, failed := chosenRun(kept, vcs, l, c, root, files, ch)
	switch {
	case timedOut:
		runs = append(runs, judge.Run{Result: lang.Amber, Cause: "timeout"})
	case failed != "":
		// The plain run tells a build failure, as on red (#990, #1023).
		r, cause, results, _, _ := runner.UnitsIn(vcs, l, c, root, files, shadow, units)
		if cause != "compile-error" {
			return s, failed
		}
		s.Units = results
		runs = append(runs, judge.Run{Result: r, Cause: cause})
	case len(units) > 0 && !slices.ContainsFunc(ran, func(u lang.Unit) bool {
		return slices.ContainsFunc(units, func(a lang.Unit) bool { return covermap.Covers(a, u) })
	}):
		// None of them is left (#277): all tests say whether the project has
		// any, and the plain run's results name the tests that failed (#1000).
		var r lang.Result
		var cause string
		r, cause, s.Units, _, problem = runner.UnitsIn(vcs, l, c, root, files, shadow, nil)
		runs = append(runs, judge.Run{Result: r, Cause: cause})
	default:
		// A unit can fail under coverage yet pass plainly (#118): settle
		// re-runs the failed units plainly, as coverageResult does.
		var r lang.Result
		var cause string
		var results map[lang.UnitID]bool
		r, cause, results, problem = settle(vcs, l, c, root, files, shadow, ran)
		s.Units = results
		runs = append(runs, judge.Run{Result: r, Cause: cause})
	}
	last := &runs[len(runs)-1]
	if last.Result, last.Cause, counting = count(last.Result, last.Cause, s.Units); counting != "" {
		return s, counting
	}
	if runs[0].Result == lang.Red {
		// The dirty run's red stands if the second run is green or does not
		// build, which as amber would allow the edit (#643); else the second
		// run's result is the answer: red, or amber with units unknown.
		unbuilt := last.Cause == "compile-error"
		runs[0].Final = last.Result == lang.Green || unbuilt
		both := map[lang.UnitID]bool{}
		maps.Copy(both, dirtyRan)
		for u, passed := range s.Units { // a test that failed in either run failed
			was, ran := dirtyRan[u]
			both[u] = passed && (was || !ran)
		}
		s.Units = both
		if unbuilt || last.Result == lang.Red && last.Cause != "" {
			s.Units = nil // units unknown, or a failure no unit carries
		}
	}
	s.Result, s.Cause = judge.Settle(runs)
	return s, problem
}
