package check

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// The base of the judged dir is written from the project's repo (#1963): the
// dir is in none. Another root is the project's port's to answer.
func TestTreeViewReadTreeWritesTheBase(t *testing.T) {
	project, revs, dir := earlierJudged(t)
	v, _ := viewOf(project, "/repo", revs.Head, revs.Earlier, dir)

	for root, want := range map[string]string{dir: "a.toy\n", "/repo": "old\n"} {
		to := t.TempDir()
		at, err := v.ReadTree(root, revs.Earlier, to)
		if err != nil || at != to {
			t.Errorf("ReadTree(%s) = %q, %v; want %q", root, at, err, to)
		}
		if b, err := os.ReadFile(filepath.Join(to, "a.toy")); string(b) != want {
			t.Errorf("ReadTree(%s) writes a.toy %q, %v; want %q", root, b, err, want)
		}
	}
}

// The ignored files of the judged dir are the project's (#1963), but those
// that are a change there: of a dir that holds one, the other files, and none
// of a vendor folder, which is not copied. Another root is the project's
// port's to answer.
func TestTreeViewIgnoredLeavesOutTheChanges(t *testing.T) {
	project, revs := vcstest.State{
		Tracked:     []string{"a.toy", "sub/b.toy"},
		Ignored:     []string{"env", "new.toy", "gen/x", "gen/new.toy", "cache/y", "sub/e", "vendor/z"},
		IgnoredDirs: []string{"gen/", "cache/", "vendor/"},
	}.Memory(t, "/repo")
	dir := t.TempDir()
	for _, f := range []string{"a.toy", "sub/b.toy", "env", "new.toy", "gen/x", "gen/new.toy", "cache/y", "sub/e"} {
		fixture.WriteFile(t, filepath.Join(dir, f), f+"\n")
	}
	v, _ := viewOf(namesIn{project, []string{"gen/new.toy", "new.toy", "vendor/z"}}, "/repo", revs.Head, revs.Head, dir)

	for root, want := range map[string][]string{
		dir:         {"cache/", "env", "gen/x", "sub/e"},
		"/repo/sub": {"e"},
	} {
		got, err := v.Ignored(root)
		slices.Sort(got)
		if err != nil || !slices.Equal(got, want) {
			t.Errorf("Ignored(%s) = %q, %v; want %q", root, got, err, want)
		}
	}
}
