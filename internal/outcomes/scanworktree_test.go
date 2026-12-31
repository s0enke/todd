package outcomes_test

import (
	"maps"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/outcomes"
)

// The .git of a worktree is a file that names a path of this machine. It is
// not in the tree either, so a worktree has the key of its clone (#2079).
func TestScanLeavesOutTheGitFileOfAWorktree(t *testing.T) {
	clone := fixture.Committed(t, map[string]string{"calc.go": "package calc\n"})
	worktree := filepath.Join(t.TempDir(), "worktree")
	fixture.Git(t, clone, "worktree", "add", "-q", "--detach", worktree)

	want, err := outcomes.Scan(git.Adapter{}, clone)
	if err != nil {
		t.Fatal(err)
	}
	got, err := outcomes.Scan(git.Adapter{}, worktree)
	if err != nil {
		t.Fatal(err)
	}
	if !maps.Equal(got, want) || len(got) != 1 {
		t.Errorf("the worktree's tree is %v, want the clone's %v, with calc.go only", got, want)
	}
}
