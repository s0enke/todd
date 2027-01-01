package mutation

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// cutPassOne is caughtPassOne whose helper runs give a report of the verdicts
// they had before a cut (#1732), in the report's own lines, and whose stats
// name a type-check removal by an "r <id>" line.
type cutPassOne struct{ caughtPassOne }

func (p cutPassOne) PassOneFor(run lang.PassOneRun) lang.Language {
	return cutPassOneRun{p.caughtPassOne.PassOneFor(run).(caughtPassOneRun)}
}

func (cutPassOne) PassOneStats(b []byte) lang.PassOneStats {
	var s lang.PassOneStats
	for _, m := range statusIDs(b, "r") {
		s.TypeCheckRemovedMutants = append(s.TypeCheckRemovedMutants, lang.PassOneRemoved{ID: m.ID})
	}
	return s
}

// cutPassOneRun is cutPassOne's helper run.
type cutPassOneRun struct{ caughtPassOneRun }

func (cutPassOneRun) CutFile() string { return "verdicts" }

func (cutPassOneRun) CutReport(b []byte) []byte { return b }

// Report gives no report of a run cut off at TODD_MUTATION_TIMEOUT, also
// when its helper wrote verdicts (#1732): only Caught's pass one takes them,
// and the detection map gets no answer from them (#1605).
func TestReportOfACutRunIsNone(t *testing.T) {
	root := caughtInRoot(t)
	c := runner.LoadConfig()
	c.MutationTimeout = 2 * time.Second
	c.KillGrace = time.Millisecond
	l := streamCutPassOne{cutPassOne{newCaughtPassOne(`echo '{"verdict":{"is":"k m1"}}'; sleep 30`)}}

	b, problem := Report(git.Adapter{}, l, l.PassOneFor(lang.PassOneRun{}), c, root, ".", nil, nil)

	if b != nil || problem == "" {
		t.Errorf("report %q, problem %q; want none and the cut", b, problem)
	}
}
