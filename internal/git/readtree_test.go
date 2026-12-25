package git

import (
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// The Git adapter writes each ReadTree row's tree with real git (#978).
func TestReadTreeContract(t *testing.T) {
	for _, r := range vcstest.ReadTreeRows {
		t.Run(r.Name, func(t *testing.T) {
			dir := repoOf(t, r.State)
			if err := r.Check(Adapter{}, dir, revsOf(t, dir, r.State)); err != nil {
				t.Error(err)
			}
		})
	}
}

// git writes the tree, so a link, a mode and a line ending are the tree's
// as a checkout has them, whatever is on disk (#978): the in-memory adapter
// holds content only.
func TestReadTreeWritesWhatACheckoutWrites(t *testing.T) {
	root := fixture.Committed(t, map[string]string{".gitattributes": "*.txt text eol=crlf\n", "a.txt": "a\n", "run.sh": "x\n", "plain.sh": "y\n"})
	if err := os.Chmod(filepath.Join(root, "run.sh"), 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "link")
	if err := os.Symlink("run.sh", link); err != nil {
		t.Fatal(err)
	}
	fixture.Git(t, root, "add", "-A")
	fixture.Git(t, root, "commit", "-qm", "modes")
	for _, err := range []error{
		os.Chmod(filepath.Join(root, "run.sh"), 0o644),
		os.Chmod(filepath.Join(root, "plain.sh"), 0o755),
		os.Remove(link),
		os.WriteFile(link, []byte("a file\n"), 0o644),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
	dir := t.TempDir()

	if _, err := (Adapter{}).ReadTree(root, "HEAD", dir); err != nil {
		t.Fatal(err)
	}

	if to, err := os.Readlink(filepath.Join(dir, "link")); err != nil || to != "run.sh" {
		t.Errorf("link is %q, %v; want a link to run.sh", to, err)
	}
	for name, executable := range map[string]bool{"run.sh": true, "plain.sh": false} {
		info, err := os.Stat(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if got := info.Mode()&0o100 != 0; got != executable {
			t.Errorf("%s has mode %v, want executable %v", name, info.Mode(), executable)
		}
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "a.txt")); string(got) != "a\r\n" {
		t.Errorf("a.txt is %q, want the line ending of .gitattributes", got)
	}
}

// gitFiles are the files of root's .git with their content.
func gitFiles(t *testing.T, root string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(filepath.Join(root, ".git"), func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		files[p] = string(b)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// ReadTree writes nothing into the repo's .git (#1697), and leaves no
// index of its own behind, also when git knows no such tree (#978).
func TestReadTreeLeavesNothingBehind(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"a.txt": "a\n"})
	dir := t.TempDir()
	t.Setenv("TMPDIR", t.TempDir())
	before := gitFiles(t, root)

	if _, err := (Adapter{}).ReadTree(root, "HEAD", dir); err != nil {
		t.Error(err)
	}
	if _, err := (Adapter{}).ReadTree(root, "no-such-tree", dir); err == nil {
		t.Error("an unknown tree: no error")
	}

	if after := gitFiles(t, root); !maps.Equal(after, before) {
		t.Errorf(".git holds\n%q\nwant it as before:\n%q", after, before)
	}
	if left, _ := os.ReadDir(os.TempDir()); len(left) != 0 {
		t.Errorf("left on disk: %v", left)
	}
}

// A tree named like an option of git is one the repo does not know (#978):
// read-tree --empty would give a tree with no file.
func TestReadTreeTakesNoOption(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"a.txt": "a\n"})

	if _, err := (Adapter{}).ReadTree(root, "--empty", t.TempDir()); err == nil {
		t.Error("the tree --empty: no error")
	}
}

// A tree-ish can name a path of a revision, HEAD: the top (#978).
func TestReadTreeTakesAPathOfARevision(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"a.txt": "a\n"})
	dir := t.TempDir()

	if _, err := (Adapter{}).ReadTree(root, "HEAD:", dir); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "a.txt")); string(got) != "a\n" {
		t.Errorf("a.txt of HEAD: = %q, want %q", got, "a\n")
	}
}

// A tree that git cannot write, here into a dir that is gone, and a temp
// dir that todd cannot make for the index are errors (#978).
func TestReadTreeFails(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"a.txt": "a\n"})

	if _, err := (Adapter{}).ReadTree(root, "HEAD", filepath.Join(t.TempDir(), "gone")); err == nil {
		t.Error("a dir that is gone: no error")
	}

	dir := t.TempDir()
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "gone"))
	if _, err := (Adapter{}).ReadTree(root, "HEAD", dir); err == nil {
		t.Error("no temp dir: no error")
	}
	if left, _ := os.ReadDir(dir); len(left) != 0 {
		t.Errorf("no temp dir: the tree is written all the same: %v", left)
	}
}
