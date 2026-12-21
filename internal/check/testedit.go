package check

import (
	"cmp"
	"os"
	"path/filepath"

	"github.com/s0enke/todd/internal/added"
	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/refactor"
	"github.com/s0enke/todd/internal/result"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runport"
	"github.com/s0enke/todd/internal/testedit"
	"github.com/s0enke/todd/internal/vcs"
	"github.com/s0enke/todd/internal/weakened"
)

// checkTest applies a test change in a shadow copy and allows it if the
// tests there end red or amber from broken code (ADR 0009), or pass as a
// refactor step.
func checkTest(kept____ runport.KeptMaps, kept___ runport.KeptMaps, kept__ runport.KeptMaps, kept_ runport.KeptMaps, kept runport.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string) judge.Verdict {
	if r, ok := base.Load(root); ok && r.Restored(vcs, root, file, content) {
		return judge.Allow("code-unchanged") // the last green again: nothing to judge (#957)
	}
	refresh := func() {
		if cycle.CodeClean(l, root, c.Base) {
			_, _ = result.BeforeOf(kept____, vcs, l, c, root, nil) // saves the map of HEAD for the edits after it (#259); not on amber (#621)
		}
	}
	after, problem := result.StateThen(kept____, vcs, l, c, root, map[string]string{file: content}, false, refresh)
	var touched []string
	var candidates, lost []lang.Mutant
	if after.Result == lang.Red { // a problem leaves no red result
		touched, candidates, lost, problem = weakened.OfLost(kept____, vcs, l, c, root, file, content, after)
	}
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	if len(lost) > 0 {
		return judge.WeakenedLost(touched, candidates, lost)
	}
	after.RemovalTests = endsRemoval(kept_, vcs, l, c, root, file, content) // a step of a removal, red or its end (#1001, #1028)
	if r, ok := base.Load(root); ok {                                       // production is the tree's: a test edit does not touch it (#1104)
		after.ChangedSinceLastGreen = r.ChangedBy(vcs, root) // named on a deny that reads the last green (#1246)
		after.UpstreamMoved = upstreamMoved(c, root, r)      // named beside them (#1254)
		after.ProdAtLastGreen = base.ProdSame(vcs, l, listedOnce{r, after.ChangedSinceLastGreen}, root)
		last, _ := r.File(root, file) // not there at the last green: none
		old, _ := os.ReadFile(filepath.Join(root, file))
		after.TestsBackToLastGreen = cycle.BackTo(l, last, old, []byte(content)) // the cycle's own tests taken back (#1147)
		after.OwnTests, _ = cycle.OwnTouched(l, last, old, []byte(content))      // the cycle's own tests changed (#1403)
	}
	if o := transition(kept_, vcs, l, c, root, lang.Test, judge.State{}, after); o.Next == judge.Final {
		return o.Verdict
	}
	v := refactor.OfGated(kept____, kept___, kept__, vcs, l, c, root, file, content, after, func() judge.Verdict {
		return gate(kept___, kept, vcs, l, c, root, file, content, cycle.ChangedSince(vcs, l, root, base.For(vcs, l, root, c), lang.Production), false)
	})
	if after.RemovalTests { // its green end is a judged step, the last green's map moved through it and its read units run again (#1384)
		since := base.For(vcs, l, root, c)
		if cov, p := refactor.LastGreenMap(kept__, vcs, l, root, since); p == "" {
			return base.RemovalEndedRun(kept, vcs, l, c, root, file, content, v, cov, cycle.ChangedSince(vcs, l, root, since, lang.Production))
		}
	}
	if v.Cause != "refactor" || !testedit.AddsTests(l, root, file, content) {
		return testEdited(kept___, kept__, kept, vcs, l, c, root, file, content, v)
	}
	kills, problem := added.Of(kept___, vcs, l, c, root, file, content)
	return testEdited(kept___, kept__, kept, vcs, l, c, root, file, content, cmp.Or(judge.Problem(problem), judge.AddedTests(kills)))
}

// testEdited is base.TestEdited for v, a test edit's verdict, after the
// test files changed since the last green are judged when v moves the
// last green (#1579). Their deny stands in its place, and the last green
// stays.
func testEdited(kept__ runport.KeptMaps, kept_ runport.KeptMaps, kept runport.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string, v judge.Verdict) judge.Verdict {
	if base.TestEditMoves(vcs, l, root, file, content, v) {
		if w := refactor.ChangedTestsSince(kept__, kept_, kept, vcs, l, c, root, file, content); w.Verdict != "allow" {
			return w
		}
	}
	return base.TestEdited(vcs, l, root, file, content, v)
}

// upstreamMoved are the files upstream delivered when its base under the
// last green r moved, logged on a metrics line with both bases (#1254).
func upstreamMoved(c runner.Config, root string, r base.Record) []string {
	now, files := r.UpstreamMoved(root)
	if len(files) > 0 {
		c.LogLine("last green upstream moved", "old", r.Base, "new", now, "files", files)
	}
	return files
}

// endsRemoval says whether the test edit of file to content only deletes
// inside the tests the removal since the last green broke (#1001): the
// production files changed since then and the last green's map tell
// which.
func endsRemoval(kept runport.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string) bool {
	since := base.For(vcs, l, root, c) // the last green (Q86), else T0 (#560)
	ran, _ := removedSince(kept, l, root, since, cycle.ChangedSince(vcs, l, root, since, lang.Production))
	broken := map[string]bool{}
	for u := range ran {
		broken[lang.TopTest(u[1])] = true // a subtest breaks its top-level test (#1279)
	}
	old, _ := os.ReadFile(filepath.Join(root, file))
	return removalTests(l, broken, old, []byte(content))
}

// removedSince is ranRemoved for the production files now (path ->
// content) changed since the last green since: the units that ran a line
// the removal since then deleted, if all of it deletes (#1003).
func removedSince(kept runport.KeptMaps, l lang.Language, root string, since cycle.Base, now map[string]string) (map[lang.UnitID]bool, bool) {
	was := map[string]string{}
	for f := range now {
		b, _ := since.File(root, f) // a new file: none
		was[f] = string(b)
	}
	m, _ := base.Map(kept, root)
	return ranRemoved(l, m, was, now)
}
