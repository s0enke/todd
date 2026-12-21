package git

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// ReadTree checks out tree, as the repo at root names it, into the
// worktree dir: dir's files become tree's (#1663). HEAD names another
// commit in dir, so a name read in dir gives the wrong files.
func TestReadTreeChecksOutTheTreeIntoDir(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"a.txt": "a\n"})
	fixture.WriteFile(t, filepath.Join(root, "a.txt"), "b\n")
	fixture.Git(t, root, "commit", "-qam", "b")
	dir := filepath.Join(t.TempDir(), "wt")
	fixture.Git(t, root, "worktree", "add", "--detach", dir, "HEAD^")

	if out, err := ReadTree(root, "HEAD", dir); err != nil {
		t.Fatalf("ReadTree: %v\n%s", err, out)
	}

	if got, _ := os.ReadFile(filepath.Join(dir, "a.txt")); string(got) != "b\n" {
		t.Errorf("dir's a.txt is %q, want %q", got, "b\n")
	}
}

// A tree the repo at root does not know is an error, with git's output.
func TestReadTreeOfAnUnknownTreeFails(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"a.txt": "a\n"})
	dir := filepath.Join(t.TempDir(), "wt")
	fixture.Git(t, root, "worktree", "add", "--detach", dir, "HEAD")

	out, err := ReadTree(root, "no-such-tree", dir)

	if err == nil || len(out) == 0 {
		t.Errorf("got %q, %v; want git's output and an error", out, err)
	}
}
