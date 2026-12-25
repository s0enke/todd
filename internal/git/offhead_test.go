package git

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// OffHead names the files whose content on disk differs from HEAD, staged
// or not, and the ones deleted since (#1575): git checkout HEAD -- puts
// them back. A file new since HEAD has no content there to go back to.
func TestOffHeadNamesTheFilesGitCanPutBack(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"a.go": "package a\n", "b.go": "package a\n", "d/c.go": "package d\n", "e": "package a\n"})
	fixture.WriteFiles(t, root, map[string]string{"a.go": "package a\n\nvar x = 1\n", "d/c.go": "package d\n\nvar y = 1\n", "n.go": "package a\n"})
	fixture.GitRaw(t, root, "add", "d/c.go", "n.go")
	if err := os.Remove(filepath.Join(root, "e")); err != nil {
		t.Fatal(err)
	}

	if got, want := (Adapter{}).OffHead(root), []string{"a.go", "d/c.go", "e"}; !slices.Equal(got, want) {
		t.Errorf("OffHead = %q, want %q", got, want)
	}
}

// No repo, no files to put back.
func TestOffHeadOutsideARepoNamesNone(t *testing.T) {
	if got := (Adapter{}).OffHead(t.TempDir()); len(got) != 0 {
		t.Errorf("OffHead = %q, want none", got)
	}
}
