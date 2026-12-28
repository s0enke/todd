package git

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// The Git adapter gives each ChangedIn row real git's answer (#978).
func TestChangedInContract(t *testing.T) {
	for _, r := range vcstest.ChangedInRows {
		t.Run(r.Name, func(t *testing.T) {
			dir := repoOf(t, r.State)
			if err := r.Check(Adapter{}, dir, revsOf(t, dir, r.State)); err != nil {
				t.Error(err)
			}
		})
	}
}

// judged is a repo and the dir that ReadTree wrote its staged tree into,
// with a file beside the tree's in each dir. crlf.txt is the same in HEAD
// and the tree, with a line ending that .gitattributes does not ask for.
func judged(t *testing.T) (root, tree, dir string) {
	t.Helper()
	root = fixture.Committed(t, map[string]string{"crlf.txt": "a\r\n", "same.txt": "s\n", "sub/b.txt": "b\n"})
	fixture.WriteFile(t, filepath.Join(root, ".gitattributes"), "*.txt text\n")
	fixture.Git(t, root, "add", ".gitattributes")
	fixture.Git(t, root, "commit", "-qm", "attributes")
	fixture.WriteFile(t, filepath.Join(root, "sub", "b.txt"), "new\n")
	fixture.Git(t, root, "add", "sub/b.txt")
	tree = fixture.Git(t, root, "write-tree")
	dir = t.TempDir()
	if _, err := (Adapter{}).ReadTree(root, tree, dir); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFiles(t, dir, map[string]string{"gen.txt": "g\n", "sub/gen.txt": "g\n"})
	return root, tree, dir
}

// git reads the dir as a checkout of the repo that has tree staged (#978):
// a file whose line endings are not what .gitattributes asks for is changed,
// and so is one beside the tree's that no ignore file names.
func TestChangedInReadsTheDir(t *testing.T) {
	root, tree, dir := judged(t)

	for _, r := range []struct {
		below string
		want  []string
	}{
		{"", []string{"crlf.txt", "gen.txt", "sub/b.txt", "sub/gen.txt"}},
		{"sub", []string{"b.txt", "gen.txt"}},
	} {
		got, err := Adapter{}.ChangedIn(filepath.Join(root, r.below), "HEAD", tree, filepath.Join(dir, r.below))
		if slices.Sort(got); err != nil || !slices.Equal(got, r.want) {
			t.Errorf("below %q: %q, %v; want %q", r.below, got, err, r.want)
		}
	}
}

// A file of the base that the tree lacks and the dir holds is named once,
// though git's diff and its list of untracked files both name it (#978).
func TestChangedInNamesAFileOnce(t *testing.T) {
	files := map[string]string{"a.txt": "a\n", "b.txt": "b\n", "c.txt": "c\n"}
	root := fixture.Committed(t, files)
	fixture.Git(t, root, "rm", "-q", "--cached", "b.txt", "c.txt")
	tree := fixture.Git(t, root, "write-tree")
	dir := t.TempDir()
	fixture.WriteFiles(t, dir, files)

	if got, err := (Adapter{}).ChangedIn(root, "HEAD", tree, dir); err != nil || !slices.Equal(got, []string{"b.txt", "c.txt"}) {
		t.Errorf("ChangedIn = %q, %v; want b.txt and c.txt, each once", got, err)
	}
}

// An empty file of the tree that is gone from the dir is changed (#978): the
// in-memory adapter gives the same answer.
func TestChangedInNamesAnEmptyFileGoneFromTheDir(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"e.txt": "", "gone.txt": ""})
	dir := t.TempDir()
	fixture.WriteFile(t, filepath.Join(dir, "e.txt"), "")

	if got, err := (Adapter{}).ChangedIn(root, "HEAD", "HEAD", dir); err != nil || !slices.Equal(got, []string{"gone.txt"}) {
		t.Errorf("ChangedIn = %q, %v; want gone.txt", got, err)
	}
}

// A tree named like an option of git is one the repo does not know (#978).
func TestChangedInTakesNoOption(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"a.txt": "a\n"})

	if got, err := (Adapter{}).ChangedIn(root, "HEAD", "--empty", t.TempDir()); err == nil {
		t.Errorf("the tree --empty: ChangedIn = %q; want an error", got)
	}
}

// A repo that sets diff.autoRefreshIndex to false gets the same answer: git
// would name every file, for an index without the files' stat data (#978).
func TestChangedInNeedsNoRefreshedIndex(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"a.txt": "a\n"})
	fixture.Git(t, root, "config", "diff.autoRefreshIndex", "false")
	dir := t.TempDir()
	fixture.WriteFile(t, filepath.Join(dir, "a.txt"), "a\n")

	if got, err := (Adapter{}).ChangedIn(root, "HEAD", "HEAD", dir); err != nil || len(got) != 0 {
		t.Errorf("ChangedIn = %q, %v; want none", got, err)
	}
}

// ChangedIn writes nothing into the repo's .git (#1697) and leaves no index
// of its own behind; without a temp dir for that index it cannot tell (#978).
func TestChangedInLeavesNothingBehind(t *testing.T) {
	root, tree, dir := judged(t)
	gone := filepath.Join(t.TempDir(), "gone")
	t.Setenv("TMPDIR", t.TempDir())
	before := gitFiles(t, root)

	if _, err := (Adapter{}).ChangedIn(root, "HEAD", tree, dir); err != nil {
		t.Errorf("cannot tell the changes: %v", err)
	}
	if _, err := (Adapter{}).ChangedIn(root, "HEAD", "no-such-tree", dir); err == nil {
		t.Error("an unknown tree: it says it can tell")
	}

	if after := gitFiles(t, root); !maps.Equal(after, before) {
		t.Errorf(".git holds\n%q\nwant it as before:\n%q", after, before)
	}
	if left, _ := os.ReadDir(os.TempDir()); len(left) != 0 {
		t.Errorf("left on disk: %v", left)
	}
	t.Setenv("TMPDIR", gone)
	if got, err := (Adapter{}).ChangedIn(root, "HEAD", tree, dir); err == nil {
		t.Errorf("no temp dir: %q, and it says it can tell", got)
	}
}
