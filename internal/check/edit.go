package check

import (
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/result"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/start"
	"github.com/s0enke/todd/internal/testedit"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/toddignore"
	"github.com/s0enke/todd/internal/vcs"
)

// readTree is the tree that an edit's check read.
type readTree struct {
	files    map[string]string // the listed files with their content (path -> content)
	accepted bool              // the check judged the edit on this tree: it can be saved as the seen tree (#1700)
}

// checkEdit is the verdict of judgeEdit.
func checkEdit(vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string) judge.Verdict {
	v, _ := judgeEdit(runwire.Broker, runwire.Kept, vcs, l, c, root, file, content)
	return v
}

// judgeEdit is the verdict on an edit that sets file to content, and the tree
// that the check read for it: none where the verdict needs no tree. On a tree
// that todd has not seen it first makes a start (#1700), also before an allow
// that runs no test: else that allow would mark the tree as seen.
func judgeEdit(broker runner.MapsBroker, kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string) (judge.Verdict, readTree) {
	c.LogLine("check start", "file", file, "root", root) // before any tool runs: which file is under check (#891)
	if !filepath.IsLocal(file) {
		return judge.Denied("todd-error", "the file "+file+" is not inside the project "+root), readTree{}
	}
	raw := l.Classify(file) // the adapter's own kind, before #629 reclassification
	if raw == lang.Other {
		if filepath.Clean(file) == ".toddignore" {
			return toddignored(vcs, l, root, content), readTree{}
		}
		return judge.Allow("other"), readTree{}
	}
	if toddignore.Hides(vcs, root, file) {
		return judge.Denied("toddignore-hides-code", "the .toddignore hides "+filepath.ToSlash(file)+" from the guard, a production or test file (#1085): keep code out of .toddignore"), readTree{}
	}
	c.Read = base.DiskFiles(vcs, l, root)
	s, started, problem := start.Before(kept, vcs, l, c, root)
	if problem != "" { // no run took place: the tree stays unseen (Q152)
		return judge.Denied("todd-error", problem), readTree{}
	}
	v := judgeCode(broker, kept, vcs, l, c, root, file, content, raw)
	if started {
		v.Start = s.Word()
	}
	return v, readTree{files: c.Read, accepted: true}
}

// judgeCode is the verdict on an edit that sets file, a code file of the kind
// raw by its name, to content. The early allows run no test, or only the ones
// that they need. A test edit and a production edit then have their own gates.
func judgeCode(broker runner.MapsBroker, kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string, raw lang.Kind) judge.Verdict {
	if cycle.CodeUnchangedBy(l, root, file, content) {
		return judge.Allow("code-unchanged")
	}
	// Only a _test.go file (raw Test): nothing outside its package can use
	// what it adds, so one dir's tests are every use, and an addition no test
	// names (#1052) or a method the flip analysis proves adds no interface
	// (#1054) runs nothing. A test package (#629, raw Production reclassified)
	// is imported from other dirs, so it keeps the judged path.
	if raw == lang.Test && (testedit.UnusedAddition(l, root, file, content) || flipUnused(vcs, l, c, root, file, content)) {
		return judge.Allow("unused-addition")
	}
	if raw == lang.Test && testNotBuilt(vcs, l, c, root, file, content) { // no build compiles it: it runs no test (#1410)
		return judge.Allow("test-not-built")
	}
	// A testing helper's code is test code (#629) where the judged tree's
	// listing and the last green's own tree both mark its dir (#1684).
	l, problem := judgedKinds(vcs, l, c, root, map[string]string{file: content}, func() ([]string, string) {
		return base.LastGreenTestPackages(kept, vcs, l, l.(lang.TestPackager), c, root)
	})
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	if l.Classify(file) == lang.Test {
		v := checkTest(broker, kept, vcs, l, c, root, file, content)
		if raw == lang.Production && v.Cause == "test-passes" { // a testing helper: a way out that needs no commit (Q135)
			v.Reason += ". A testing helper is test code (Q104), so no red test earns its change: take the red test back, and any production code no test runs with it, change the helper while the tests are green, then add the test again (#1684)"
		}
		return v
	}
	return prodEditSteps(broker, kept, vcs, l, c, root, file, content, judge.State{})
}

// toddignored guards an edit to .toddignore. Since #1082 the base honors it,
// so an edit that makes it newly list a production or test file would hide
// that file from the guard: no coverage, no mutants, allowed unjudged (#1085).
// Such an edit is denied; unlisting a file, or listing only non-code, stays an
// allowed other edit.
func toddignored(vcs vcs.VCS, l lang.Language, root, content string) judge.Verdict {
	was := toddignore.Listed(vcs, root)
	for _, f := range slices.Sorted(maps.Keys(toddignore.Lists(vcs, root, content))) {
		if !was[f] && l.Classify(filepath.FromSlash(f)) != lang.Other {
			return judge.Denied("toddignore-hides-code", ".toddignore would newly hide "+f+" from the guard, a production or test file (#1082): keep code out of .toddignore")
		}
	}
	return judge.Allow("other")
}

// flipUnused: an edit that only gives old test types methods lands those types
// in Decls (the #1053 rule), so UnusedAddition misses it. Run the flip analysis
// over the method names the edit adds and let FlipUnused fold the types it
// proves gain no interface; a language without the analysis folds nothing. An
// analysis that cannot run leaves the types out of noflip, which FlipUnused
// treats as flips, the fail-safe (#1054).
func flipUnused(vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string) bool {
	flip := runner.Flip(vcs, l, c, root, map[string]string{file: content})
	if flip == nil {
		return false
	}
	old, _ := os.ReadFile(filepath.Join(root, file))
	e, _ := testedit.Changes(l, old, []byte(content))
	if len(e.Methoded) == 0 {
		return false
	}
	noflip, _ := flip(filepath.Dir(file), e.Methoded)
	return testedit.FlipUnused(l, root, file, content, noflip)
}

// runAfter runs the tests with file set to content, a production edit on a
// tree in the state before. It returns before with the results of a rerun on
// that tree, and the state after the edit with its facts.
func runAfter(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string, before judge.State) (was, after judge.State, problem string) {
	files := map[string]string{file: content}
	switch {
	case before.Result == lang.Green && c.Checkpoint != nil: // the whole change since the base: no map to move
		after, problem = result.State(kept, vcs, l, c, root, files, false)
		after = removalSoFar(kept, vcs, l, c, root, file, content, after) // a removal goes on (#1003)
	case before.Result == lang.Green: // one run for the verdict and the map (Q91, #548)
		if after, problem = result.AfterGreen(kept, vcs, l, c, root, files); problem != "" {
			return before, after, problem
		}
		// A removal (#1000): the last green's map says which tests ran
		// the lines the edit deletes. A new file has none to delete.
		m, _ := base.Map(kept, l, c, root)
		old, _ := os.ReadFile(filepath.Join(root, file))
		after = removal(l, m, file, old, []byte(content), after)
		after.EndedAtDirty = after.Cause == "compile-error"
		base.Checked(root) // a green tree ends the skip base (#606)
	case before.Result == lang.Red:
		// A build the edit fails that stops a test building which passed
		// before (Q67) is denied at the dirty run: no affected run can undo
		// it (#1132).
		after, problem = result.StateUnless(kept, vcs, l, c, root, files, func(s judge.State) bool {
			var o judge.Outcome
			o, before = transitionReran(kept, vcs, l, c, root, lang.Production, before, removalSoFar(kept, vcs, l, c, root, file, content, s))
			return o.Verdict.Cause == "breaks-build"
		})
		after = removalSoFar(kept, vcs, l, c, root, file, content, after) // a removal goes on (#1003)
	default:
		// On an amber tree, whatever made it amber, a dirty run that does
		// not build ends the check (#606): a test broken meanwhile is found
		// at the next step that builds.
		ended := false
		after, problem = result.StateUnless(kept, vcs, l, c, root, files, func(judge.State) bool {
			ended = true
			return true
		})
		if ended { // allowed amber: nothing reads the facts below
			after.EndedAtDirty = true
			return before, after, problem
		}
		after = removalSoFar(kept, vcs, l, c, root, file, content, after) // a removal goes on (#1003)
	}
	if r, ok := base.Load(root); ok { // a production edit: the test files on disk are the tree's after it
		after.ChangedSinceLastGreen = r.ChangedBy(vcs, root) // named on a deny that reads the last green (#1247)
		after.UpstreamMoved = upstreamMoved(vcs, c, root, r) // named beside them (#1254)
		after.TestsAtLastGreen = base.TestsSame(vcs, l, listedOnce{r, after.ChangedSinceLastGreen}, root)
	}
	return before, after, problem
}
