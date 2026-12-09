package base

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
)

// The first step since the last full check that ends at its dirty run
// writes its tree as T0, with each code file's content; a later such step
// keeps it, and a full check drops it (#606).
func TestSkipBase(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": add, "calc_test.toy": tested})
	if _, ok := SkipBase(root); ok {
		t.Fatal("a T0 before any step that skipped its affected run")
	}

	Skipped(toy.Toy{}, root)
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), add+sub)
	Skipped(toy.Toy{}, root)

	r, ok := SkipBase(root)
	got, err := r.File(root, "calc.toy")
	if !ok || err != nil || string(got) != add {
		t.Errorf("T0's calc.toy: %q, %v, %v; want the first skip's", got, ok, err)
	}
	Checked(root)
	if _, ok := SkipBase(root); ok {
		t.Error("a T0 after a full check")
	}
}

// A T0 that cannot be written is an error (#606): the step that ended at
// its dirty run must not read later as no such step.
func TestSkippedCannotWrite(t *testing.T) {
	cache := filepath.Join(t.TempDir(), "cache")
	fixture.WriteFile(t, cache, "a file, not a dir")
	t.Setenv("XDG_CACHE_HOME", cache)
	root := fixture.Committed(t, map[string]string{"calc.toy": add, "calc_test.toy": tested})
	if err := Skipped(toy.Toy{}, root); err == nil {
		t.Error("no error for a T0 that could not be written")
	}
}
