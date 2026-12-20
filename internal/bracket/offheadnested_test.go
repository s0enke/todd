package bracket

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/gittest"
)

// In a project below the repo top, OffHead names only the project's files,
// relative to it (roborev 1780).
func TestOffHeadInAProjectBelowTheRepoTop(t *testing.T) {
	top := gittest.Repo(t, map[string]string{"p/a.go": "package p\n", "other/b.go": "package other\n"})
	gittest.Write(t, top, map[string]string{"p/a.go": "package p\n\nvar x = 1\n", "other/b.go": "package other\n\nvar y = 1\n"})

	if got, want := git.OffHead(filepath.Join(top, "p")), []string{"a.go"}; !slices.Equal(got, want) {
		t.Errorf("OffHead = %q, want %q", got, want)
	}
}
