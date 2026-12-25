package check

import (
	"os"
	"testing"

	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// worktree's done removes the worktree through the port: its dir is gone.
// That git then no longer lists it (#1663) is the adapter's part, pinned in
// internal/git by TestAdapterWorktreeIsRootAtRev.
func TestWorktreeDoneRemovesTheWorktree(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // done drops a cache: not the user's
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := t.TempDir()
	port, _ := vcstest.State{Tracked: []string{"a.txt"}}.Memory(t, root)
	dir, done, problem := worktree(port, root, "HEAD")
	if problem != "" {
		t.Fatal(problem)
	}
	if _, err := os.Stat(dir); err != nil {
		t.Fatalf("no worktree before done: %v", err)
	}

	done()

	if _, err := os.Stat(dir); err == nil {
		t.Errorf("%s is still there after done", dir)
	}
}
