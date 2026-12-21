package toddignore

import (
	"maps"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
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
