package check

import (
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/result"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/vcs"
)

// prodEditSteps asks the state machine for each next step of the production
// edit of file to content and runs it (#1341). before and after are the states
// that the caller knows: a checkpoint knows both, the check of an edit gives
// the zero State for a run that is still to do. The order of the steps is
// fixed, so there is no loop: a step that did not run cannot repeat.
func prodEditSteps(broker runner.MapsBroker, kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string, before, after judge.State) judge.Verdict {
	files := map[string]string{file: content}
	var problem string
	o := transition(kept, vcs, l, c, root, lang.Production, before, after)
	if o.Next == judge.RunBefore {
		if before, problem = result.BeforeOf(kept, vcs, l, c, root, files); problem != "" {
			return judge.Denied("todd-error", problem)
		}
		o = transition(kept, vcs, l, c, root, lang.Production, before, after)
	}
	if o.Next == judge.RunAfter {
		if before, after, problem = runAfter(kept, vcs, l, c, root, file, content, before); problem != "" {
			return judge.Denied("todd-error", problem)
		}
		o = transition(kept, vcs, l, c, root, lang.Production, before, after)
	}
	//exhaustive:enforce
	switch o.Next { // make lint fails on a step that is not named here (#1343)
	case judge.Final:
		return sinceSkipBase(kept, vcs, l, c, root, files, after, after.EndedAtDirty, o.Verdict)
	case judge.RefactorCheck, judge.OverImplementedGate: // the gate below; a refactor check from broken code too (#643)
	case judge.RunBefore, judge.RunAfter, judge.RunBeforeFailed: // never come here: run above, the last one by transition
	case judge.TestRefactorCheck, judge.RemovalStep, judge.TestLastGreen, judge.OwnTestsAtLastGreen, judge.WeakenedCheck, judge.AddedCheck: // never come here: steps of a test edit
	}
	return sinceSkipBase(kept, vcs, l, c, root, files, after, false, prodGate(broker, kept, vcs, l, c, root, file, content, o.Next == judge.RefactorCheck))
}
