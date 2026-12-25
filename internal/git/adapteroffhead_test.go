package git

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// OffHead are root's files that a checkout of HEAD puts back: changed or
// deleted since; a new one is not (#1670).
func TestAdapterOffHeadNamesWhatHeadPutsBack(t *testing.T) {
	top := fixture.Committed(t, map[string]string{"p/a.go": "a\n", "p/gone.go": "a\n", "p/same.go": "a\n", "other/b.go": "a\n"})
	fixture.WriteFiles(t, top, map[string]string{"p/a.go": "b\n", "p/new.go": "a\n", "other/b.go": "b\n"})
	if err := os.Remove(filepath.Join(top, "p", "gone.go")); err != nil {
		t.Fatal(err)
	}

	if got, want := (Adapter{}).OffHead(filepath.Join(top, "p")), []string{"a.go", "gone.go"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
