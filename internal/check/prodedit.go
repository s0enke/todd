package check

import (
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
