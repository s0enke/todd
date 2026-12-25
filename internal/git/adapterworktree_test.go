package git

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// Worktree gives root's own dir in a new worktree of rev, and remove takes
// the worktree out of the repo and off the disk (#1670).
func TestAdapterWorktreeIsRootAtRev(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	top := fixture.Committed(t, map[string]string{"p/a.txt": "a\n"})
	fixture.Git(t, top, "branch", "old")
	fixture.WriteFile(t, filepath.Join(top, "p", "a.txt"), "b\n")
	fixture.Git(t, top, "commit", "-qam", "b")
	before := fixture.Git(t, top, "worktree", "list", "--porcelain")

	dir, remove, err := Adapter{}.Worktree(filepath.Join(top, "p"), "old")
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "a.txt")); string(got) != "a\n" {
		t.Errorf("a.txt in the worktree is %q, want %q", got, "a\n")
	}

	remove()

	if after := fixture.Git(t, top, "worktree", "list", "--porcelain"); after != before {
		t.Errorf("git lists\n%s\nwant the worktrees before:\n%s", after, before)
	}
	if left, _ := filepath.Glob(filepath.Join(tmp, "todd-base-*")); len(left) != 0 {
		t.Errorf("left on disk: %q", left)
	}
}

// A rev the repo does not know is an error, git's message with no space
// around it, and leaves no dir.
func TestAdapterWorktreeOfAnUnknownRevFails(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	root := fixture.Committed(t, map[string]string{"a.txt": "a\n"})

	_, _, err := Adapter{}.Worktree(root, "no-such-rev")

	if err == nil || err.Error() != "fatal: invalid reference: no-such-rev" {
		t.Errorf("got error %v, want git's message", err)
	}
	if left, _ := filepath.Glob(filepath.Join(tmp, "todd-base-*")); len(left) != 0 {
		t.Errorf("left on disk: %q", left)
	}
}
