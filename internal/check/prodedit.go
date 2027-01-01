package check

import (
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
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
