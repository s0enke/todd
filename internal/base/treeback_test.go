package base

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/vcs"
)

// treeThen is a base where a.txt was "then" and new.txt wasn't there.
type treeThen struct{}

func (b treeThen) File(root, f string) ([]byte, error) { return b.FileBy(nil, root, f) }
func (treeThen) FileBy(_ vcs.VCS, _, f string) ([]byte, error) {
	if f == "a.txt" {
		return []byte("then"), nil
	}
	return nil, fs.ErrNotExist
}
func (treeThen) ChangedBy(vcs.VCS, string) []string { return []string{"a.txt", "new.txt"} }

// The last green's copy has each changed file as it was then, and none
// new since (#1033).
func TestTreeSetsTheLastGreenBack(t *testing.T) {
	root := t.TempDir()
	for name, content := range map[string]string{"a.txt": "now", "new.txt": "new"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	dir, problem := Tree(git.Adapter{}, root, treeThen{})

	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	a, err := os.ReadFile(filepath.Join(dir, "a.txt"))
	if _, gone := os.Stat(filepath.Join(dir, "new.txt")); problem != "" || err != nil || string(a) != "then" || gone == nil {
		t.Errorf("got a.txt %q (%v), new.txt there: %v, problem %q; want a.txt then and no new.txt", a, err, gone == nil, problem)
	}
}
