package git

import (
	"os"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// remove takes the worktree off the disk also where git does not: git
// refuses to remove a locked one (#1670, roborev 3964).
func TestAdapterWorktreeRemovesALockedOneFromDisk(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	root := fixture.Committed(t, map[string]string{"a.txt": "a\n"})
	dir, remove, err := Adapter{}.Worktree(root, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	fixture.Git(t, root, "worktree", "lock", dir)

	remove()

	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("the worktree is still on disk: %v", err)
	}
}
