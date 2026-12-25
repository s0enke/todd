package check

import (
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// worktree's done takes the worktree out of the repo, not only off the
// disk: git lists the worktrees of before the add (#1663).
func TestWorktreeDoneRemovesTheWorktreeFromTheRepo(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // done drops a cache: not the user's
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"a.txt": "a\n"})
	before := fixture.Git(t, root, "worktree", "list", "--porcelain")
	_, done, problem := worktree(VCS, root, "HEAD")
	if problem != "" {
		t.Fatal(problem)
	}

	done()

	if after := fixture.Git(t, root, "worktree", "list", "--porcelain"); after != before {
		t.Errorf("git lists\n%s\nwant the worktrees before the add:\n%s", after, before)
	}
}
