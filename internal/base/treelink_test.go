package base

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// linkedRepo is a project whose tracked directory d is a link now, to a
// directory outside it that holds an x of its own, that directory, and the
// project's repo.
func linkedRepo(t *testing.T) (root, outside string, repo vcstest.Memory) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	root, repo = vcstest.Committed(t, map[string]string{"keep": "k\n", "d/x": "head\n"})
	outside = t.TempDir()
	fixture.WriteFile(t, filepath.Join(outside, "x"), "now\n")
	replaceByLink(t, filepath.Join(root, "d"), outside)
	repo.Paths = append(repo.Paths, "d")
	delete(repo.OnDisk, "d/x")
	return root, outside, repo
}

// stays fails t unless path holds now.
func stays(t *testing.T, path string) {
	t.Helper()
	if b, err := os.ReadFile(path); err != nil || string(b) != "now\n" {
		t.Errorf("%s = %q, %v; want it as it was", path, b, err)
	}
}

// A file new since the last green under a link that is new too: the copy
// has neither, and the file behind the link stays (#1534, roborev 2086).
func TestTreeLeavesOutALinkAndTheFileUnderIt(t *testing.T) {
	root, outside, repo := linkedRepo(t)

	dir, problem := Tree(repo, root, greenOf(repo, root, map[string]string{"keep": "k\n"}))

	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	if _, err := os.Lstat(filepath.Join(dir, "d")); problem != "" || !os.IsNotExist(err) {
		t.Errorf("problem %q, d: %v; want none, and no d", problem, err)
	}
	stays(t, filepath.Join(outside, "x"))
}

// A changed file that is a link to a file outside now: the copy has a
// regular file with the green's content and the mode of a new file, and the
// link's target stays (#1534).
func TestTreeSetsALinkBackAsARegularFile(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	root, repo := vcstest.Committed(t, map[string]string{"calc.toy": "head\n"})
	outside := filepath.Join(t.TempDir(), "calc.toy")
	fixture.WriteFile(t, outside, "now\n")
	replaceByLink(t, filepath.Join(root, "calc.toy"), outside)
	fresh := filepath.Join(t.TempDir(), "fresh")
	if err := os.WriteFile(fresh, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	want, err := os.Stat(fresh)
	if err != nil {
		t.Fatal(err)
	}

	dir, problem := Tree(repo, root, greenOf(repo, root, map[string]string{"calc.toy": "green\n"}))

	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	at := filepath.Join(dir, "calc.toy")
	if fi, err := os.Lstat(at); problem != "" || err != nil || fi.Mode() != want.Mode() {
		t.Fatalf("problem %q, %v, %v; want a file of mode %v", problem, fi, err, want.Mode())
	}
	if b, err := os.ReadFile(at); err != nil || string(b) != "green\n" {
		t.Errorf("got %q, %v; want the green's content", b, err)
	}
	stays(t, outside)
}

// A file new since the last green under a link git ignores, so that the
// link stays in the copy: a problem that names the file and the link, and
// no copy.
func TestTreeUnderALinkThatStays(t *testing.T) {
	root, outside, repo := linkedRepo(t)
	fixture.WriteFile(t, filepath.Join(root, ".gitignore"), "/d\n")
	repo.Paths = []string{"keep", "d/x", ".gitignore"} // d is ignored now: Files does not name it

	dir, problem := Tree(repo, root, greenOf(repo, root, map[string]string{"keep": "k\n"}))

	if dir != "" || !strings.HasPrefix(problem, "todd could not copy the tree of the last green (d/x is under a link (d)") {
		_ = os.RemoveAll(dir)
		t.Errorf("got %q, problem %q; want d/x under the link d", dir, problem)
	}
	stays(t, filepath.Join(outside, "x"))
}
