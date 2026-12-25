package git

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// The adapter asks git at root, not in the working directory (#489): there,
// a linked worktree's .git names a gitdir the container does not mount, and
// a git that discovers it exits 128.
func TestFileAndChangedInRepoIgnoreTheWorkingDirectorysGit(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"a.txt": "a\n"})
	fixture.WriteFiles(t, root, map[string]string{"a.txt": "a2\n"})
	cwd := t.TempDir()
	fixture.WriteFiles(t, cwd, map[string]string{".git": "gitdir: /nowhere/.git/worktrees/w\n"})
	t.Chdir(cwd)

	if got, err := (Adapter{}).File(root, "HEAD", "a.txt"); err != nil || string(got) != "a\n" {
		t.Errorf("File: got %q, %v; want %q, no error", got, err, "a\n")
	}
	if names, ok := (Adapter{}).ChangedInRepo(root, "HEAD"); !ok || !slices.Equal(names, []string{"a.txt"}) {
		t.Errorf("ChangedInRepo: got %q, %v; want [a.txt], true", names, ok)
	}
}
