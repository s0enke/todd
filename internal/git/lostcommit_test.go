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

// A commit whose object git finds and cannot read is a failure, and no lost
// commit. Both errors hold git's message (#2162).
func TestFileTellsALostCommitFromABrokenOne(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"a.go": "a\n"})
	id := strings.TrimSpace(fixture.Git(t, root, "rev-parse", "HEAD"))
	object := filepath.Join(root, ".git", "objects", id[:2], id[2:])
	if err := os.Remove(object); err != nil { // git writes it read-only
		t.Fatal(err)
	}

	if got, err := (Adapter{}).File(root, id, "a.go"); got != nil || !errors.Is(err, vcs.ErrNoCommit) || !strings.Contains(err.Error(), "fatal: ") {
		t.Errorf("File at a commit with no object: got %q, %v; want vcs.ErrNoCommit with git's message", got, err)
	}

	fixture.WriteFile(t, object, "no object")
	_, err := Adapter{}.File(root, id, "a.go")
	if err == nil || errors.Is(err, vcs.ErrNoCommit) || !strings.Contains(err.Error(), "fatal: ") {
		t.Errorf("File at a broken commit: got %v, want a failure with git's message", err)
	}
}
