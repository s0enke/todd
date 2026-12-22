package base

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// Where git fails, the walk leaves git's own files out, as the shadow copy
// does: a .git directory git does not take for a repository, and a linked
// worktree's .git file (#560).
func TestListedWithoutGitSkipsGitFiles(t *testing.T) {
	root := t.TempDir()
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), add)
	fixture.WriteFile(t, filepath.Join(root, ".git", "config"), "broken")
	fixture.WriteFile(t, filepath.Join(root, "sub", ".git"), "gitdir: /nowhere\n")
	fixture.WriteFile(t, filepath.Join(root, "sub", "mul.toy"), mul)
	m := vcstest.Memory{T: t, Top: root, NoRepo: true}

	if got := listed(m, root); !slices.Equal(got, []string{"calc.toy", "sub/mul.toy"}) {
		t.Errorf("got %v, want calc.toy and sub/mul.toy", got)
	}
	if gone := listed(m, filepath.Join(root, "gone")); len(gone) != 0 {
		t.Errorf("a root that is gone lists %v, want none", gone)
	}
}
