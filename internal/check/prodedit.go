package check

import (
	"os"
	"path/filepath"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/refactor"
	"github.com/s0enke/todd/internal/result"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/vcs"
)

// prodEditSteps asks the state machine for the next step of the production edit
// of file to content and runs it, until there is a verdict (#1341). before is
// the state before the edit: a checkpoint knows it, an edit's check gives the
// zero State and the loop runs the tests for it.
func prodEditSteps(broker runner.MapsBroker, kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string, before judge.State) judge.Verdict {
	files := map[string]string{file: content}
	var after judge.State
	var problem string
	for {
		o := transition(kept, vcs, l, c, root, lang.Production, before, after)
		switch o.Next {
		case judge.RunBefore:
			before, problem = result.BeforeOf(kept, vcs, l, c, root, files)
		case judge.RunAfter:
			before, after, problem = runAfter(kept, vcs, l, c, root, file, content, before)
		case judge.Final:
			return sinceSkipBase(kept, vcs, l, c, root, files, after, after.EndedAtDirty, o.Verdict)
		default: // judge.RefactorCheck, from broken code too (#643), or judge.OverImplementedGate
			return sinceSkipBase(kept, vcs, l, c, root, files, after, false, prodGate(broker, kept, vcs, l, c, root, file, content, o.Next == judge.RefactorCheck))
		}
		if problem != "" {
			return judge.Denied("todd-error", problem)
		}
	}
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
		after = removalSoFar(kept, vcs, l, c, root, file, content, after) // a removal goes on (#1003)
		after.EndedAtDirty = ended
	}
	if r, ok := base.Load(root); ok { // a production edit: the test files on disk are the tree's after it
		after.ChangedSinceLastGreen = r.ChangedBy(vcs, root) // named on a deny that reads the last green (#1247)
		after.UpstreamMoved = upstreamMoved(vcs, c, root, r) // named beside them (#1254)
		after.TestsAtLastGreen = base.TestsSame(vcs, l, listedOnce{r, after.ChangedSinceLastGreen}, root)
	}
	return before, after, problem
}

// prodGate is the cycle-end gate (Q57) after the production edit of file to
// content. green: the edit is a refactor against the last green.
func prodGate(broker runner.MapsBroker, kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string, green bool) judge.Verdict {
	// Every production file changed since the last green (Q86), not only
	// this one: the others may have changed while the tests stayed red (#134).
	v := gateOf(broker, vcs, l, c, root, file, content, cycle.ChangedProduction(vcs, l, root, base.For(vcs, l, root, c), file, content), green)
	// Its allow moves the record once the test files changed since the last
	// green are judged too (#1579); a test edit judged them before its gate.
	// Mutants judge them, so nothing does with mutants off (#2260).
	if v.Verdict == "allow" && !c.MutantsOff {
		if w := refactor.ChangedTestsSince(broker, kept, vcs, l, c, root, file, content); w.Verdict != "allow" {
			return w
		}
	}
	return base.Recorded(kept, vcs, l, c, root, file, content, sure(vcs, v))
}
