package check

import (
	"cmp"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/result"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/vcs"
)

// sinceSkipBase keeps the skip base for v, the verdict of a step: a step that
// skipped its affected run writes it, unless there is one; an allowed step
// that ran them is denied for a test broken since the skip base, or drops it
// (#606, Q119).
func sinceSkipBase(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string, after judge.State, skipped bool, v judge.Verdict) judge.Verdict {
	if skipped {
		if err := base.Skipped(vcs, l, root); err != nil {
			return judge.Denied("todd-error", "todd could not write the skip base, the tree before this step ("+err.Error()+")")
		}
		return v
	}
	if v.Verdict != "allow" {
		return v
	}
	if broke, ok := brokenSinceSkipBase(kept, vcs, l, c, root, files, after); ok {
		return broke
	}
	if v = sure(vcs, v); v.Verdict != "allow" {
		return v
	}
	base.Checked(root)
	return v
}

// brokenSinceSkipBase judges a step whose tests ran after steps that ended at
// their dirty run (#606, Q119): a unit that fails after it, passed at the
// skip base and whose test is unchanged since was broken by the edits since.
// The units with no stored result at the skip base (Q88) run in its tree. ok
// is false when none broke. An edit's check with no map of the last green
// that finds none broken, but left out a failing test that may be another
// package's than the changed one, has no verdict (#1422).
func brokenSinceSkipBase(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string, after judge.State) (v judge.Verdict, ok bool) {
	sb, ok := base.SkipBase(root)
	if !ok {
		return v, false
	}
	edited := sb.ChangedBy(vcs, root)
	for f := range files {
		edited = append(edited, f)
	}
	slices.Sort(edited)
	edited = slices.Compact(edited)
	base.EnsureMap(kept, vcs, l, c, root)
	m, mapped := base.Map(kept, l, c, root) // none: a changed test's package is unknown
	noMap := ""                             // why an edit's check has none
	if c.T0 && !mapped {
		noMap = cmp.Or(base.LastGreenMapped(kept, vcs, l, c, root), "todd could not write the coverage map")
	}
	if !slices.Contains(slices.Collect(maps.Values(after.Units)), false) {
		return v, false // none to judge: the language's command can cost a run (#1917)
	}
	changed := changedTestUnits(vcs, l, c, root, sb, files, m.Map) // a code-unchanged file's tests are judged (Q85, #1542)
	unsure := map[string]struct{}{}                                // names of failing tests left out that may be another package's
	own := func(u lang.UnitID) bool {                              // a changed test's own unit; any package's when its package is unknown (#1207)
		if slices.Contains(changed, u) {
			return true
		}
		is := slices.Contains(changed, lang.UnitID{"", u[1]})
		if is && noMap != "" && maybeElsewhere(after.Units, u) {
			unsure[u[1]] = struct{}{}
		}
		return is
	}
	noneBroken := func() (judge.Verdict, bool) {
		if len(unsure) == 0 {
			return judge.Verdict{}, false
		}
		names := strings.Join(slices.Sorted(maps.Keys(unsure)), ", ")
		return judge.Denied("todd-error", noMap+", so it does not know which package's "+names+" was changed, or if the edits to "+strings.Join(edited, ", ")+" broke another package's: try the edit again"), true
	}
	removalOwn := func(u lang.UnitID) bool { // a removal's are its own, unbuilt packages too (#1000)
		return after.Deletion && (u[1] == "" || after.RanDeleted[u])
	}
	var failing []lang.Unit
	for u, passed := range after.Units {
		if !passed && !removalOwn(u) && !own(u) {
			failing = append(failing, lang.Unit{Package: u[0], Test: u[1]})
		}
	}
	if len(failing) == 0 {
		return noneBroken()
	}
	start := time.Now()
	results, problem := result.UnitsAtBase(vcs, l, c, root, sb, failing)
	c.Emit(domainevent.SkipBaseRan{Units: len(failing), Took: time.Since(start)})
	if problem != "" {
		return judge.Denied("todd-error", problem), true
	}
	broken := map[string]struct{}{}
	for id, passed := range results { // only the units asked for: a run gives more, such as a parent's subtests (#1525)
		asked := slices.ContainsFunc(failing, func(u lang.Unit) bool { // a whole package's unit asks for its tests (roborev 1567 F1)
			return u.Package == id[0] && (u.Test == id[1] || u.Test == "")
		})
		if passed && asked && !own(id) { // a test changed since is not broken (roborev 1573)
			broken[id[1]] = struct{}{}
		}
	}
	if len(broken) == 0 {
		return noneBroken()
	}
	names := judge.FirstNames(slices.Sorted(maps.Keys(broken)))
	return judge.Denied("breaks-passing-test", names+" passed before the edits to "+strings.Join(edited, ", ")+": if intended, change "+names+" first so it expects the new behaviour"), true
}

// maybeElsewhere says whether another package than u's can have a test of
// u's name: one ran it, or failed as a whole, which hides its tests. Known
// gap for a language that does not name the changed test's package
// (lang.TestFilePackager, #1917; PHP): a changed test that gives no
// unit, such as one in a file no build compiles, is not seen, and u is taken
// for it.
func maybeElsewhere(units map[lang.UnitID]bool, u lang.UnitID) bool {
	for o, passed := range units {
		if o[0] != u[0] && (o[1] == u[1] || o[1] == "" && !passed) {
			return true
		}
	}
	return false
}
