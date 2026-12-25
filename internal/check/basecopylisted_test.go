package check

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
)

// A base copy holds no file that .toddignore lists (Q78), and none is removed
// through a link (#1963): a is a link to a dir outside at the base, and a
// folder on disk, so the list names a/x. A committed vendor folder is there,
// as git writes it.
func TestBaseCopyLeavesOutTheListedFiles(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		".toddignore": "a/x\nb/y\n",
		"b/y":         "y\n",
		"vendor/z":    "z\n",
	})
	outside := t.TempDir()
	fixture.WriteFile(t, filepath.Join(outside, "x"), "x\n")
	link := filepath.Join(root, "a")
	linkTo(t, link, outside)
	fixture.Git(t, root, "add", "a")
	fixture.Git(t, root, "commit", "-qm", "link")
	if err := os.Remove(link); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(link, "x"), "now\n")

	dir, done, problem := baseByGit(git.Adapter{}, copyVendorToy{}, root, "HEAD")

	if problem != "" {
		t.Fatalf("problem %q", problem)
	}
	defer done()
	if _, err := os.Lstat(filepath.Join(dir, "b", "y")); !os.IsNotExist(err) {
		t.Errorf("b/y: %v; want it left out", err)
	}
	if to, err := os.Readlink(filepath.Join(dir, "a")); to != outside {
		t.Errorf("a: %q, %v; want the link of the base", to, err)
	}
	has(t, filepath.Join(outside, "x"), "x\n")
	has(t, filepath.Join(dir, "vendor", "z"), "z\n")
}
