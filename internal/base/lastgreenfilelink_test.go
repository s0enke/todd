package base

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/vcs"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// replaceByLink makes at a link to to.
func replaceByLink(t *testing.T, at, to string) {
	t.Helper()
	if err := os.RemoveAll(at); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(to, at); err != nil {
		t.Fatal(err)
	}
}

// greenOf is the record of files, at the HEAD repo gives root.
func greenOf(repo vcs.VCS, root string, files map[string]string) Record {
	r, _ := Next(toy.Toy{}, Record{}, files, Step{Allowed: true, Green: true, Judged: true})
	return atHead(repo, root, r, files)
}

// setBack fails t unless Tree's copy of root at r has each of want (path ->
// content) as a regular file.
func setBack(t *testing.T, repo vcs.VCS, root string, r Record, want map[string]string) {
	t.Helper()
	dir, kept, problem := TreeKept(repo, root, r)
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	if problem != "" || len(kept) != 0 {
		t.Fatalf("problem %q, kept %q; want none", problem, kept)
	}
	for f, content := range want {
		at := filepath.Join(dir, f)
		if fi, err := os.Lstat(at); err != nil || !fi.Mode().IsRegular() {
			t.Errorf("%s: %v, %v; want a regular file", f, fi, err)
		}
		if b, err := os.ReadFile(at); string(b) != content {
			t.Errorf("%s = %q, %v; want %q", f, b, err, content)
		}
	}
}

// A file that is no code and is a link at the green and now is set back as
// a regular file (roborev 2122 #1, #1534), and the file it points to too.
func TestTreeSetsAnAliasBack(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	root, repo := vcstest.Committed(t, map[string]string{"data.txt": "1\n"})
	data := filepath.Join(root, "data.txt")
	fixture.WriteFile(t, data, "2\n")
	replaceByLink(t, filepath.Join(root, "alias.txt"), data)
	repo.Paths = append(repo.Paths, "alias.txt")
	r := greenOf(repo, root, map[string]string{"data.txt": "2\n", "alias.txt": "2\n"})
	fixture.WriteFile(t, data, "now\n")

	setBack(t, repo, root, r, map[string]string{"data.txt": "2\n", "alias.txt": "2\n"})

	stays(t, data)
}

// So is one that became a link after the green (roborev 2122 #2).
func TestTreeSetsBackALinkMadeAfterTheGreen(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	root, repo := vcstest.Committed(t, map[string]string{"data.txt": "1\n"})
	r := greenOf(repo, root, map[string]string{"data.txt": "2\n"})
	outside := filepath.Join(t.TempDir(), "out.txt")
	fixture.WriteFile(t, outside, "now\n")
	replaceByLink(t, filepath.Join(root, "data.txt"), outside)

	setBack(t, repo, root, r, map[string]string{"data.txt": "2\n"})

	stays(t, outside)
}

// So is one whose target is missing (roborev 2131 #1): the target is not
// made.
func TestTreeSetsADanglingLinkBack(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	root, repo := vcstest.Committed(t, map[string]string{"data.txt": "1\n"})
	r := greenOf(repo, root, map[string]string{"data.txt": "2\n"})
	missing := filepath.Join(t.TempDir(), "missing")
	replaceByLink(t, filepath.Join(root, "data.txt"), missing)

	setBack(t, repo, root, r, map[string]string{"data.txt": "2\n"})

	if _, err := os.Lstat(missing); !os.IsNotExist(err) {
		t.Errorf("the link's target: %v; want it missing", err)
	}
}

// A file under a directory that is a link now is set back in a directory
// of the copy (roborev 2113 #1).
func TestTreeSetsAFileUnderALinkedDirectoryBack(t *testing.T) {
	root, outside, repo := linkedRepo(t)

	setBack(t, repo, root, greenOf(repo, root, map[string]string{"keep": "k\n", "d/x": "2\n"}), map[string]string{"d/x": "2\n"})

	stays(t, filepath.Join(outside, "x"))
}

// A file that was a link at the green and is a regular file now has the
// green's content (roborev 2122 #3).
func TestLastGreenFileKeepsTheContentOfALinkThatIsGone(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	root, repo := vcstest.Committed(t, map[string]string{"flag": "1\n"})
	outside := filepath.Join(t.TempDir(), "flag")
	fixture.WriteFile(t, outside, "on\n")
	replaceByLink(t, filepath.Join(root, "flag"), outside)
	r := greenOf(repo, root, map[string]string{"flag": "on\n"})
	if err := os.Remove(filepath.Join(root, "flag")); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "flag"), "off\n")

	b, err := LastGreenFile(repo, root, r, "flag")

	if string(b) != "on\n" || err != nil {
		t.Errorf("got %q, %v; want the green's on", b, err)
	}
}

// A code file through a link has the record's content.
func TestLastGreenFileGivesACodeFileThroughALink(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	root, repo := vcstest.Committed(t, map[string]string{"calc.toy": "head\n"})
	outside := filepath.Join(t.TempDir(), "calc.toy")
	fixture.WriteFile(t, outside, "green\n")
	replaceByLink(t, filepath.Join(root, "calc.toy"), outside)
	r := greenOf(repo, root, map[string]string{"calc.toy": "green\n"})
	fixture.WriteFile(t, outside, "now\n")

	b, err := LastGreenFile(repo, root, r, "calc.toy")

	if string(b) != "green\n" || err != nil {
		t.Errorf("got %q, %v; want the record's green", b, err)
	}
}
