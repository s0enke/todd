package git

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// The Git adapter gives each Project row real git's answer (#2079).
func TestProjectContract(t *testing.T) {
	t.Setenv("GIT_AUTHOR_DATE", "2026-01-01T00:00:00Z") // the same message is the same commit in each repo
	t.Setenv("GIT_COMMITTER_DATE", "2026-01-01T00:00:00Z")
	for _, r := range vcstest.ProjectRows {
		t.Run(r.Name, func(t *testing.T) {
			one, other := t.TempDir(), filepath.Join(t.TempDir(), "other")
			if !r.NoRepo {
				repoWithRoots(t, one, r.Commits)
			}
			switch {
			case r.Clone:
				fixture.Git(t, one, "clone", "-q", one, other)
				fixture.Git(t, other, "commit", "-q", "--allow-empty", "-m", "ahead")
			case r.Worktree:
				fixture.Git(t, one, "worktree", "add", "-q", "--detach", other)
			case !r.NoRepo:
				repoWithRoots(t, other, r.OtherCommits)
			}
			for _, dir := range []string{filepath.Join(one, r.Root), filepath.Join(other, r.OtherRoot)} {
				if err := os.MkdirAll(dir, 0o755); err != nil {
					t.Fatal(err)
				}
			}
			if err := r.Check(Adapter{}, one, Adapter{}, other); err != nil {
				t.Error(err)
			}
		})
	}
}

// repoWithRoots makes a repo in dir whose HEAD merges one root commit for
// each of messages, in that order; HEAD is the root commit itself when there
// is one, and no commit when there is none.
func repoWithRoots(t *testing.T, dir string, messages []string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	fixture.Git(t, dir, "init", "-q")
	tree := fixture.Git(t, dir, "write-tree") // of an empty index
	merge := []string{"commit-tree", "-m", "merge"}
	head := ""
	for _, m := range messages {
		head = fixture.Git(t, dir, "commit-tree", "-m", m, tree)
		merge = append(merge, "-p", head)
	}
	if len(messages) > 1 {
		head = fixture.Git(t, dir, append(merge, tree)...)
	}
	if head != "" {
		fixture.Git(t, dir, "update-ref", "HEAD", head)
	}
}
