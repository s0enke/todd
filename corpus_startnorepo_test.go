package todd_test

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/check"
	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// TestCorpusStartWithoutRepository plays each toy scenario that states a
// start in a directory that is not a git repository (#1702): no git state is
// a condition of a start, so each verdict, cause and start is the one that
// the catalogue states for a repository. There is nothing to commit, so a
// commit step does nothing.
func TestCorpusStartWithoutRepository(t *testing.T) {
	for _, id := range toyScenarios(t) {
		t.Run("toy/"+id, func(t *testing.T) {
			t.Parallel()
			sc := readScenario(t, id) // in the subtest: a broken scenario fails only its own
			if !slices.ContainsFunc(sc.Steps, func(s corpus.Step) bool { return s.Start != nil }) {
				return
			}
			var fx corpus.Fixture
			readYAML(t, corpus.FixturePath(corpusDir, "toy", id), &fx)
			files, err := corpus.Files(corpusDir, "toy", fx)
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			t.Cleanup(func() { cachedir.Drop(dir) }) // the record is in the user's cache: a parallel test cannot set HOME
			for name, content := range files {
				write(t, filepath.Join(dir, name), content)
			}
			recordStart(t, toy.Toy{}, "toy", dir, fx, sc.Record)

			for i, step := range sc.Steps {
				ch := fx.Steps[i]
				if step.Kind == "edit" {
					checkStartStep(t, dir, ch, step, i)
				}
				if step.Lands() {
					landEach(t, dir, ch)
				}
			}
		})
	}
}

// checkStartStep checks the edit of step i in dir, and compares its verdict,
// its cause and its start with what the step states.
func checkStartStep(t *testing.T, dir string, ch corpus.Change, step corpus.Step, i int) {
	got := check.Check(runwire.Broker, runwire.Kept, gitAdapter, toy.Toy{}, runner.LoadConfig(), dir, ch.File, applyChange(t, dir, ch))
	if got.Verdict != step.Expect || got.Cause != step.Cause {
		t.Errorf("step %d (%s): got %s %q, want %s %q (reason %q)", i+1, step.Does, got.Verdict, got.Cause, step.Expect, step.Cause, got.Reason)
	}
	if step.Start != nil && *step.Start != (got.Start != "") {
		t.Errorf("step %d (%s): start %q, want one: %v", i+1, step.Does, got.Start, *step.Start)
	}
}
