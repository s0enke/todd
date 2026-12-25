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
		got, ok := Adapter{}.ChangedIn(filepath.Join(root, r.below), "HEAD", tree, filepath.Join(dir, r.below))
		if slices.Sort(got); !ok || !slices.Equal(got, r.want) {
			t.Errorf("below %q: %q, %v; want %q", r.below, got, ok, r.want)
		}
	}
}

// ChangedIn writes nothing into the repo's .git (#1697) and leaves no index
// of its own behind; without a temp dir for that index it cannot tell (#978).
func TestChangedInLeavesNothingBehind(t *testing.T) {
	root, tree, dir := judged(t)
	gone := filepath.Join(t.TempDir(), "gone")
	t.Setenv("TMPDIR", t.TempDir())
	before := gitFiles(t, root)

	if _, ok := (Adapter{}).ChangedIn(root, "HEAD", tree, dir); !ok {
		t.Error("cannot tell the changes")
	}
	if _, ok := (Adapter{}).ChangedIn(root, "HEAD", "no-such-tree", dir); ok {
		t.Error("an unknown tree: it says it can tell")
	}

	if after := gitFiles(t, root); !maps.Equal(after, before) {
		t.Errorf(".git holds\n%q\nwant it as before:\n%q", after, before)
	}
	if left, _ := os.ReadDir(os.TempDir()); len(left) != 0 {
		t.Errorf("left on disk: %v", left)
	}
	t.Setenv("TMPDIR", gone)
	if got, ok := (Adapter{}).ChangedIn(root, "HEAD", tree, dir); ok {
		t.Errorf("no temp dir: %q, and it says it can tell", got)
	}
}
