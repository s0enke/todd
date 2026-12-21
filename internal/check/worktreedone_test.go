package check

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// worktree's done takes the worktree out of the repo, not only off the
// disk: git lists the main worktree alone afterwards (#1663).
func TestWorktreeDoneRemovesTheWorktreeFromTheRepo(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"a.txt": "a\n"})
	_, done, problem := worktree(root, "HEAD")
	if problem != "" {
		t.Fatal(problem)
	}

	done()

	if n := strings.Count(fixture.Git(t, root, "worktree", "list", "--porcelain"), "worktree "); n != 1 {
		t.Errorf("git lists %d worktrees, want 1, the main one", n)
	}
}
