package git

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// The Git adapter gives each contract row real git's answer (#1666).
func TestContract(t *testing.T) {
	for _, r := range vcstest.Rows {
		t.Run(r.Name, func(t *testing.T) {
			if err := r.Check(Adapter{}, repoOf(t, r.State)); err != nil {
				t.Error(err)
			}
		})
	}
}

// repoOf makes s in a temp dir and gives the dir: its Tracked files
// committed, its Untracked ones on disk; with NoRepo no repo at all.
func repoOf(t *testing.T, s vcstest.State) string {
	t.Helper()
	dir := t.TempDir()
	if !s.NoRepo {
		files := map[string]string{}
		for _, f := range s.Tracked {
			files[f] = f + "\n"
		}
		dir = fixture.Committed(t, files)
	}
	for _, f := range s.Untracked {
		fixture.WriteFile(t, filepath.Join(dir, f), f+"\n")
	}
	return dir
}

// The adapter writes the patterns to a temp file for git; if it cannot
// make one it gives none, and it removes the one it wrote (#1085).
func TestAdapterIgnoredByTempFile(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.go": "p\n"})

	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "does-not-exist"))
	if got := (Adapter{}).IgnoredBy(root, "calc.go\n"); len(got) != 0 {
		t.Errorf("with no temp dir: got %v, want none", got)
	}

	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	if got := (Adapter{}).IgnoredBy(root, "calc.go\n"); !got["calc.go"] {
		t.Errorf("got %v, want calc.go", got)
	}
	if entries, _ := os.ReadDir(tmp); len(entries) != 0 {
		t.Errorf("IgnoredBy left %d temp entries behind", len(entries))
	}
}
