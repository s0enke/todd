package todd_test

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/check"
	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// logic-in-another-file in a directory that is not a git repository
// (#560): without a record the base is T0, the tree of the first check, so
// the helper written while the tests are red is judged when a one-line edit
// in another file turns them green.
func TestCorpusWithoutRepository(t *testing.T) {
	const id = "over-implemented/logic-in-another-file"
	catalogue, _ := readCatalogue(t)
	sc := catalogue[id]
	var fx corpus.Fixture
	readYAML(t, corpus.FixturePath(corpusDir, "toy", id), &fx)
	files, err := corpus.Files(corpusDir, "toy", fx)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for name, content := range files {
		write(t, filepath.Join(dir, name), content)
	}

	for i, step := range sc.Steps {
		ch := fx.Steps[i]
		content := applyChange(t, dir, ch)
		got := check.Check(base.MapsFor, base.Kept, gitAdapter, toy.Toy{}, runner.LoadConfig(), dir, ch.File, content)
		if got.Verdict != step.Expect || got.Cause != step.Cause {
			t.Errorf("step %d (%s): got %s %q, want %s %q (reason %q)", i+1, step.Does, got.Verdict, got.Cause, step.Expect, step.Cause, got.Reason)
		}
		if step.Expect == "allow" {
			write(t, filepath.Join(dir, ch.File), content)
		}
	}
}
