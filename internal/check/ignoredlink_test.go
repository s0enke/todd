package check

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// An ignored link to a folder outside, where git wrote a folder (#1963): the
// folder outside keeps its files, and the copy gets none of them.
func TestCopyIgnoredEntersNoIgnoredLink(t *testing.T) {
	root, outside, dst := t.TempDir(), t.TempDir(), t.TempDir()
	port, _ := vcstest.State{Ignored: []string{"d"}}.Memory(t, root)
	fixture.WriteFile(t, filepath.Join(outside, "mine"), "outside\n")
	linkTo(t, filepath.Join(root, "d"), outside)
	fixture.WriteFile(t, filepath.Join(dst, "d", "x"), "base\n")

	if err := copyIgnored(port, toy.Toy{}, root, dst); err != nil {
		t.Error(err)
	}

	has(t, filepath.Join(outside, "mine"), "outside\n")
	has(t, filepath.Join(dst, "d", "x"), "base\n")
	if _, err := os.Lstat(filepath.Join(dst, "d", "mine")); !os.IsNotExist(err) {
		t.Errorf("the copy has the outside folder's file (%v)", err)
	}
}
