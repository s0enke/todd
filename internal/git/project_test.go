package git

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// A project's name is the root commits of HEAD, sorted, and root's folder in
// the repo (#2079). Git lists the root commits in the order it reaches them,
// which here is the order of the merge's parents: the name is the same for
// both orders.
func TestProjectNamesTheRootCommitsAndTheFolder(t *testing.T) {
	t.Setenv("GIT_AUTHOR_DATE", "2026-01-01T00:00:00Z")
	t.Setenv("GIT_COMMITTER_DATE", "2026-01-01T00:00:00Z")
	dir := t.TempDir()
	fixture.Git(t, dir, "init", "-q")
	fixture.WriteFile(t, filepath.Join(dir, "sub", "a.txt"), "a\n")
	fixture.Git(t, dir, "add", "-A")
	tree := fixture.Git(t, dir, "write-tree")
	one := fixture.Git(t, dir, "commit-tree", "-m", "one", tree)
	two := fixture.Git(t, dir, "commit-tree", "-m", "two", tree)
	sorted := strings.Join(slices.Sorted(slices.Values([]string{one, two})), " ")

	for _, r := range []struct {
		name, first, second string
	}{{"one before two", one, two}, {"two before one", two, one}} {
		fixture.Git(t, dir, "update-ref", "HEAD", fixture.Git(t, dir, "commit-tree", "-m", "merge", "-p", r.first, "-p", r.second, tree))
		if got, want := (Adapter{}).Project(dir), sorted+":"; got != want {
			t.Errorf("%s, at the top: %q, want %q", r.name, got, want)
		}
		if got, want := (Adapter{}).Project(filepath.Join(dir, "sub")), sorted+":sub/"; got != want {
			t.Errorf("%s, in sub: %q, want %q", r.name, got, want)
		}
	}
}

// Without a commit, or without a repo, a root has no project (#2079).
func TestProjectNeedsACommit(t *testing.T) {
	dir := t.TempDir()
	if got := (Adapter{}).Project(dir); got != "" {
		t.Errorf("no repo: %q, want none", got)
	}
	fixture.Git(t, dir, "init", "-q")
	if got := (Adapter{}).Project(dir); got != "" {
		t.Errorf("no commit: %q, want none", got)
	}
}
