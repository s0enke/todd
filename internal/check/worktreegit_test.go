package check

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// AddWorktree adds a detached git worktree of treeish at wt, for the repo
// at root (#1663).
func TestAddWorktreeChecksOutTreeishAtWt(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"a.txt": "a\n"})
	fixture.WriteFile(t, filepath.Join(root, "a.txt"), "b\n")
	fixture.Git(t, root, "commit", "-qam", "b")
	wt := filepath.Join(t.TempDir(), "wt")

	if out, err := AddWorktree(wt, "HEAD^", root); err != nil {
		t.Fatalf("AddWorktree: %v\n%s", err, out)
	}

	if got, _ := os.ReadFile(filepath.Join(wt, "a.txt")); string(got) != "a\n" {
		t.Errorf("wt's a.txt is %q, want %q", got, "a\n")
	}
}

// A treeish the repo does not know is an error, with git's output.
func TestAddWorktreeOfAnUnknownTreeishFails(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"a.txt": "a\n"})

	out, err := AddWorktree(filepath.Join(t.TempDir(), "wt"), "no-such-rev", root)

	if err == nil || len(out) == 0 {
		t.Errorf("got %q, %v; want git's output and an error", out, err)
	}
}

// Prefix is root's path in its repo, as git rev-parse --show-prefix gives
// it: with a trailing slash and newline; empty at the repo's top.
func TestPrefixIsRootsPathInTheRepo(t *testing.T) {
	top := fixture.Committed(t, map[string]string{"sub/dir/a.txt": "a\n"})

	if got := string(Prefix(filepath.Join(top, "sub", "dir"))); got != "sub/dir/\n" {
		t.Errorf("in sub/dir: got %q, want %q", got, "sub/dir/\n")
	}
	if got := strings.TrimSpace(string(Prefix(top))); got != "" {
		t.Errorf("at the top: got %q, want none", got)
	}
}

// RemoveWorktree removes the worktree wt from the repo at root: git no
// longer lists it, and its dir is gone, changes and all.
func TestRemoveWorktreeRemovesItFromTheRepo(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"a.txt": "a\n"})
	wt := filepath.Join(t.TempDir(), "wt")
	fixture.Git(t, root, "worktree", "add", "--detach", wt, "HEAD")
	fixture.WriteFile(t, filepath.Join(wt, "a.txt"), "changed\n")

	RemoveWorktree(root, wt)

	if n := strings.Count(fixture.Git(t, root, "worktree", "list", "--porcelain"), "worktree "); n != 1 {
		t.Errorf("git lists %d worktrees, want 1, the main one", n)
	}
	if _, err := os.Stat(wt); err == nil {
		t.Errorf("%s is still there", wt)
	}
}
