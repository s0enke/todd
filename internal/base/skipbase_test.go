package base

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
)

// The first step since the last full check that ends at its dirty run
// writes its tree as its skip base, with each code file's content; a later such step
// keeps it, and a full check drops it (#606).
func TestSkipBase(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": add, "calc_test.toy": tested})
	if _, ok := SkipBase(root); ok {
		t.Fatal("a skip base before any step that skipped its affected run")
	}

	if err := Skipped(git.Adapter{}, toy.Toy{}, root); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), add+sub)
	if err := Skipped(git.Adapter{}, toy.Toy{}, root); err != nil {
		t.Fatal(err)
	}

	r, ok := SkipBase(root)
	got, err := r.FileBy(cycle.VCS, root, "calc.toy")
	if !ok || err != nil || string(got) != add {
		t.Errorf("the skip base's calc.toy: %q, %v, %v; want the first skip's", got, ok, err)
	}
	Checked(root)
	if _, ok := SkipBase(root); ok {
		t.Error("a skip base after a full check")
	}
}

// A skip base that cannot be written is an error (#606): the step that ended at
// its dirty run must not read later as no such step.
func TestSkippedCannotWrite(t *testing.T) {
	cache := filepath.Join(t.TempDir(), "cache")
	fixture.WriteFile(t, cache, "a file, not a dir")
	t.Setenv("XDG_CACHE_HOME", cache)
	root := fixture.Committed(t, map[string]string{"calc.toy": add, "calc_test.toy": tested})
	if err := Skipped(git.Adapter{}, toy.Toy{}, root); err == nil {
		t.Error("no error for a skip base that could not be written")
	}
}
