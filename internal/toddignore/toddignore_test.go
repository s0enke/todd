package toddignore

import (
	"maps"
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// Listed are the files .toddignore lists, as the VCS port answers for its
// patterns, by slash path from root. Without .toddignore or a repo: none.
func TestListed(t *testing.T) {
	root := t.TempDir()
	fixture.WriteFile(t, filepath.Join(root, ".toddignore"), "notes/old.md\nrun.log\n")
	files := []string{".toddignore", "notes/old.md", "notes/new.md", "run.log", "calc.go"}

	if got, want := Listed(vcstest.Memory{T: t, Top: root, Files: files}, root), map[string]bool{"notes/old.md": true, "run.log": true}; !maps.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	bare := t.TempDir()
	if got := Listed(vcstest.Memory{T: t, Top: bare, Files: []string{"calc.go"}}, bare); len(got) != 0 {
		t.Errorf("without .toddignore: got %v, want none", got)
	}
	if got := Listed(vcstest.Memory{T: t, Top: root, Files: files, NoRepo: true}, root); len(got) != 0 {
		t.Errorf("without a repo: got %v, want none", got)
	}
}

// Lists asks the port the question Listed asks, with content in place of
// .toddignore's (#1085).
func TestListsAsksAsListedDoes(t *testing.T) {
	root := t.TempDir()
	content := "calc.go\ngen/a.go\n"
	fixture.WriteFile(t, filepath.Join(root, ".toddignore"), content)
	m := vcstest.Memory{T: t, Top: root, Files: []string{".toddignore", "calc.go", "gen/a.go", "gen/keep.go", "main.go"}}
	want := map[string]bool{"calc.go": true, "gen/a.go": true}

	if got := Listed(m, root); !maps.Equal(got, want) {
		t.Errorf("Listed = %v, want %v", got, want)
	}
	if got := Lists(m, root, content); !maps.Equal(got, want) {
		t.Errorf("Lists = %v, want %v", got, want)
	}
}

// Lists writes content to a temp file to match it; if it cannot make one it
// lists nothing (#1085).
func TestListsBadTempdir(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.go": "p\n"})
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "does-not-exist"))
	if got := Lists(git.Adapter{}, root, "calc.go\n"); len(got) != 0 {
		t.Errorf("with no temp dir: got %v, want none", got)
	}
}

// Lists removes the temp file it writes.
func TestListsCleansUp(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.go": "p\n"})
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	Lists(git.Adapter{}, root, "calc.go\n")
	if entries, _ := os.ReadDir(tmp); len(entries) != 0 {
		t.Errorf("Lists left %d temp entries behind", len(entries))
	}
}
