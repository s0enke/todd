package git

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/vcs"
)

// A dir and a submodule are no file at the revision, which is an answer. A
// file whose object git cannot read is a failure with git's message (#2162).
func TestFileTellsNoFileFromAFailure(t *testing.T) {
	root := t.TempDir()
	fixture.Git(t, root, "init", "-q")
	fixture.WriteFiles(t, root, map[string]string{"a.go": "a\n", "dir/b.go": "b\n"})
	fixture.Git(t, root, "add", "-A")
	fixture.Git(t, root, "update-index", "--add", "--cacheinfo", "160000,"+strings.Repeat("1", 40)+",sub")
	fixture.Git(t, root, "commit", "-q", "-m", "head")

	for _, name := range []string{"dir", "sub"} {
		if got, err := (Adapter{}).File(root, "HEAD", name); got != nil || !errors.Is(err, vcs.ErrNoFile) {
			t.Errorf("File of %s: got %q, %v; want vcs.ErrNoFile", name, got, err)
		}
	}

	blob := strings.TrimSpace(fixture.Git(t, root, "rev-parse", "HEAD:a.go"))
	if err := os.Remove(filepath.Join(root, ".git", "objects", blob[:2], blob[2:])); err != nil {
		t.Fatal(err)
	}
	_, err := Adapter{}.File(root, "HEAD", "a.go")
	if err == nil || errors.Is(err, vcs.ErrNoFile) || errors.Is(err, os.ErrNotExist) {
		t.Fatalf("File without the object: got %v, want a failure", err)
	}
	if !strings.Contains(err.Error(), "fatal: ") {
		t.Errorf("File without the object: got %v, want git's message", err)
	}
}
