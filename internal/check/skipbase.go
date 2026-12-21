package check

import (
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/result"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runport"
	"github.com/s0enke/todd/internal/vcs"
)

// sinceSkipBase keeps the skip base for v, the verdict of a step: a step that
// skipped its affected run writes it, unless there is one; an allowed step
// that ran them is denied for a test broken since the skip base, or drops it
// (#606, Q119).
func sinceSkipBase(kept runport.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string, after judge.State, skipped bool, v judge.Verdict) judge.Verdict {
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
	base.Checked(root)
	return v
}

// brokenSinceSkipBase judges a step whose tests ran after steps that ended at
// their dirty run (#606, Q119): a unit that fails after it, passed at the
// skip base and whose test is unchanged since was broken by the edits since.
// The units with no stored result at the skip base (Q88) run in its tree. ok
// is false when none broke.
func brokenSinceSkipBase(kept runport.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string, after judge.State) (v judge.Verdict, ok bool) {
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
	m, _ := base.Map(kept, root)                                       // none: a changed test's package is unknown
	changed := result.CodeChangedUnits(vcs, l, root, sb, files, m.Map) // a code-unchanged file's tests are judged (Q85, #1542)
	own := func(u lang.UnitID) bool {                                  // a changed test's own unit; any package's when its package is unknown (#1207)
		return slices.ContainsFunc(changed, func(d lang.UnitID) bool { return d[1] == u[1] && (d[0] == u[0] || d[0] == "") })
	}
	removalOwn := func(u lang.UnitID) bool { // a removal's are its own, unbuilt packages too (#1000)
		return after.Deletion && (u[1] == "" || after.RanDeleted[u])
	}
	var failing []lang.Unit
	for u, passed := range after.Units {
		if !passed && !own(u) && !removalOwn(u) {
			failing = append(failing, lang.Unit{Package: u[0], Test: u[1]})
		}
	}
	if len(failing) == 0 {
		return v, false
	}
	start := time.Now()
	results, problem := result.UnitsAtBase(vcs, l, c, root, sb, failing)
	c.LogLine("skip base run", "units", len(failing), "ms", time.Since(start).Milliseconds())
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
		return v, false
	}
	names := strings.Join(slices.Sorted(maps.Keys(broken)), ", ")
	return judge.Denied("breaks-passing-test", names+" passed before the edits to "+strings.Join(edited, ", ")+": if intended, change "+names+" first so it expects the new behaviour"), true
}
