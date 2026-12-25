package git

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// ReadTree sets a worktree's dir to tree as root's repo names it: HEAD is
// another commit in the worktree (#1670).
func TestAdapterReadTreeSetsTheWorktreeToTree(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"a.txt": "a\n"})
	fixture.WriteFile(t, filepath.Join(root, "a.txt"), "b\n")
	fixture.Git(t, root, "commit", "-qam", "b")
	dir := filepath.Join(t.TempDir(), "wt")
	fixture.Git(t, root, "worktree", "add", "--detach", dir, "HEAD^")

	if err := (Adapter{}).ReadTree(root, "HEAD", dir); err != nil {
		t.Fatal(err)
	}

	if got, _ := os.ReadFile(filepath.Join(dir, "a.txt")); string(got) != "b\n" {
		t.Errorf("a.txt in the worktree is %q, want %q", got, "b\n")
	}
}

// A tree the repo does not know is an error, git's message with no space
// around it.
func TestAdapterReadTreeOfAnUnknownTreeFails(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"a.txt": "a\n"})
	dir := filepath.Join(t.TempDir(), "wt")
	fixture.Git(t, root, "worktree", "add", "--detach", dir, "HEAD")

	err := (Adapter{}).ReadTree(root, "no-such-tree", dir)

	if err == nil || err.Error() != "fatal: Not a valid object name" {
		t.Errorf("got error %v, want git's message", err)
	}
}
