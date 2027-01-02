package todd_test

import (
	"testing"

	"github.com/s0enke/todd/internal/check"
	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// runOutsideScenario runs sc on toy: an edit step, always an allow here, is
// judged by the check, and an outside step lands with no check. It takes no
// other kind, no pending and no says.
func runOutsideScenario(t *testing.T, sc corpus.Scenario, fx corpus.Fixture) {
	t.Helper()
	files, err := corpus.Files(corpusDir, "toy", fx)
	if err != nil {
		t.Fatal(err)
	}
	dir := gitRepo(t, files)
	recordGreenBase(t, toy.Toy{}, "toy", dir, fx)

	for i, step := range sc.Steps {
		ch := fx.Steps[i]
		if step.Kind != "outside" {
			got := check.Check(runwire.Broker, runwire.Kept, gitAdapter, toy.Toy{}, runner.LoadConfig(), dir, ch.File, applyChange(t, dir, ch))
			if got.Verdict != step.Expect || got.Cause != step.Cause || got.After != step.After {
				t.Errorf("step %d (%s): got %s %q after %q, want %s %q after %q (reason %q)",
					i+1, step.Does, got.Verdict, got.Cause, got.After, step.Expect, step.Cause, step.After, got.Reason)
			}
		}
		if step.Lands() {
			land(t, dir, ch)
		}
	}
}
