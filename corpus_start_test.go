package todd_test

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/check"
	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// TestCorpusStart replays each toy scenario that states a start and checks
// whether todd makes one before it judges the step (#1700). The verdicts
// themselves are TestCorpus's job.
func TestCorpusStart(t *testing.T) {
	for _, id := range toyScenarios(t) {
		t.Run("toy/"+id, func(t *testing.T) {
			t.Parallel()
			sc := readScenario(t, id) // in the subtest: a broken scenario fails only its own
			if !slices.ContainsFunc(sc.Steps, func(s corpus.Step) bool { return s.Start != nil }) {
				return
			}
			dir, fx := scenarioRepo(t, "toy", id, sc)
			recordStart(t, toy.Toy{}, "toy", dir, fx, sc.Record)

			for i, step := range sc.Steps {
				if step.Kind == "commit" {
					commit(t, dir)
					continue
				}
				if step.Kind == "outside" {
					landEach(t, dir, fx.Steps[i])
					continue
				}
				if step.Kind != "edit" {
					t.Fatalf("step %d: kind %q not supported in a scenario that states a start", i+1, step.Kind)
				}
				ch := fx.Steps[i]
				got := check.Check(runwire.Broker, runwire.Kept, gitAdapter, toy.Toy{}, runner.LoadConfig(), dir, ch.File, applyChange(t, dir, ch))
				if step.Start != nil && *step.Start != (got.Start != "") {
					t.Errorf("step %d (%s): start %q, want one: %v", i+1, step.Does, got.Start, *step.Start)
				}
				if step.Lands() {
					land(t, dir, ch)
				}
			}
		})
	}
}
