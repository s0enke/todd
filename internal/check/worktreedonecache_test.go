package check

import (
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/fixture"
)

// worktree's done drops the cache of the worktree's dir: the cache is keyed
// by that dir, new for each worktree, so none would use it again.
func TestWorktreeDoneDropsTheWorktreesCache(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // the cache dir on macOS: not the user's
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"a.txt": "a\n"})
	dir, done, problem := worktree(VCS, root, "HEAD")
	if problem != "" {
		t.Fatal(problem)
	}
	if err := covcache.SaveHead(dir, covcache.Cache{}); err != nil {
		t.Fatal(err)
	}

	done()

	if _, ok := covcache.LoadHead(dir); ok {
		t.Error("the worktree's map of HEAD stays after done")
	}
}
