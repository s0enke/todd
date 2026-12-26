package base

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// With a git rev as the base (a checkpoint with no record), a file new
// since is left out of the copy: only a record's file it holds no content
// of stays as on disk (#1589, roborev 1966).
func TestTreeLeavesOutANewFileSinceARev(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	root, repo := vcstest.Committed(t, map[string]string{"a.txt": "1\n"})
	fixture.WriteFile(t, filepath.Join(root, "new.txt"), "new\n")
	repo.Paths = append(repo.Paths, "new.txt")

	dir, problem := Tree(repo, root, cycle.Rev("HEAD"))

	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	if _, gone := os.Stat(filepath.Join(dir, "new.txt")); problem != "" || gone == nil {
		t.Errorf("new.txt there: %v, problem %q; want no new.txt", gone == nil, problem)
	}
}
