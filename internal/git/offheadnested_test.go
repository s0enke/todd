package git

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// In a project below the repo top, OffHead names only the project's files,
// relative to it (roborev 1780).
func TestOffHeadInAProjectBelowTheRepoTop(t *testing.T) {
	top := fixture.Committed(t, map[string]string{"p/a.go": "package p\n", "other/b.go": "package other\n"})
	fixture.WriteFiles(t, top, map[string]string{"p/a.go": "package p\n\nvar x = 1\n", "other/b.go": "package other\n\nvar y = 1\n"})

	if got, want := (Adapter{}).OffHead(filepath.Join(top, "p")), []string{"a.go"}; !slices.Equal(got, want) {
		t.Errorf("OffHead = %q, want %q", got, want)
	}
}
