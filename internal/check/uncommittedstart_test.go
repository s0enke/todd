package check

import (
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// amber/clean-panic-unseen in a git repository with no commit (#1216, #561):
// the base is T0, where the panicking test already fails, so it is a
// pre-existing failure and each step keeps the verdict and the after of a
// committed start.
func TestUncommittedStartCleanPanicUnseen(t *testing.T) {
	t.Setenv("TODD_EXEC", "")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const id = "amber/clean-panic-unseen"
	dir, err := corpus.Dir()
	if err != nil {
		t.Fatal(err)
	}
	catalogue, _, err := corpus.Catalogue(dir)
	if err != nil {
		t.Fatal(err)
	}
	var fx corpus.Fixture
	if err := corpus.ReadYAML(corpus.FixturePath(dir, "toy", id), &fx); err != nil {
		t.Fatal(err)
	}
	files, err := corpus.Files(dir, "toy", fx)
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	for name, content := range files {
		fixture.WriteFile(t, filepath.Join(root, name), content)
	}
	if out, err := exec.Command("git", "-C", root, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}

	for i, step := range catalogue[id].Steps {
		ch := fx.Steps[i]
		content, err := corpus.Apply(root, ch)
		if err != nil {
			t.Fatal(err)
		}
		got := Check(base.MapsFor, base.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root, ch.File, content)
		says := step.After
		if step.Says != "" {
			says = step.Says
		}
		if got.Verdict != step.Expect || got.Cause != step.Cause || got.After != says {
			t.Errorf("step %d (%s): got %s %q after %q, want %s %q after %q (reason %q)", i+1, step.Does, got.Verdict, got.Cause, got.After, step.Expect, step.Cause, says, got.Reason)
		}
		fixture.WriteFile(t, filepath.Join(root, ch.File), content)
	}
}
