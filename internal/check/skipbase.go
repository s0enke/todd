package check

import (
	"maps"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/result"
	"github.com/s0enke/todd/internal/runner"
)

// sinceSkipBase keeps the skip base for v, the verdict of a step: a step that
// skipped its affected run writes it, unless there is one; an allowed step
// that ran them is denied for a test broken since the skip base, or drops it
// (#606, Q119).
func sinceSkipBase(l lang.Language, c runner.Config, root string, files map[string]string, after judge.State, skipped bool, v judge.Verdict) judge.Verdict {
	if skipped {
		if err := base.Skipped(l, root); err != nil {
			return judge.Denied("todd-error", "todd could not write the skip base, the tree before this step ("+err.Error()+")")
		}
		return v
	}
	if v.Verdict != "allow" {
		return v
	}
	if broke, ok := brokenSinceSkipBase(l, c, root, files, after); ok {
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
func brokenSinceSkipBase(l lang.Language, c runner.Config, root string, files map[string]string, after judge.State) (v judge.Verdict, ok bool) {
	sb, ok := base.SkipBase(root)
	if !ok {
		return v, false
	}
	edited := sb.Changed(root)
	for f := range files {
		edited = append(edited, f)
	}
	slices.Sort(edited)
	edited = slices.Compact(edited)
	m, _ := base.Map(root) // none: a changed test's package is unknown
	changed := result.DirtyUnits(l, root, sb, files, m.Map)
	own := func(u lang.UnitID) bool { // a changed test's own unit; any package's when its package is unknown (#1207)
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
	shadow, problem := base.Tree(root, sb)
	if problem != "" {
		return judge.Denied("todd-error", problem), true
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	at := map[string]string{} // the skip base's tree in the store's key: root with these set
	for _, f := range sb.Changed(root) {
		b, _ := sb.File(root, f) // a file new since the skip base: empty
		at[f] = string(b)
	}
	start := time.Now()
	_, _, results, _, problem := runner.UnitsIn(l, c, root, at, shadow, failing)
	c.LogLine("skip base run", "units", len(failing), "ms", time.Since(start).Milliseconds())
	if problem != "" {
		return judge.Denied("todd-error", problem), true
	}
	broken := map[string]struct{}{}
	for u, passed := range results {
		if passed {
			broken[u[1]] = struct{}{}
		}
	}
	if len(broken) == 0 {
		return v, false
	}
	names := strings.Join(slices.Sorted(maps.Keys(broken)), ", ")
	return judge.Denied("breaks-passing-test", names+" passed before the edits to "+strings.Join(edited, ", ")+": if intended, change "+names+" first so it expects the new behaviour"), true
}
