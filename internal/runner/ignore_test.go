package runner

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/toddignore"
)

// The shadow copy leaves out what .toddignore lists, tracked or not (Q78):
// a test that reads one fails instead of reusing a stale outcome.
func TestShadowCopyLeavesOutToddignored(t *testing.T) {
	root := fixture.Committed(t, map[string]string{".toddignore": "notes/\n", "notes/old.md": "tracked\n", "calc.go": "package calc\n"})
	fixture.WriteFile(t, filepath.Join(root, "notes/new.md"), "untracked\n")

	shadow, err := ShadowCopy(toddignore.VCS, root)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(shadow) })

	for path, want := range map[string]bool{"notes/old.md": false, "notes/new.md": false, "calc.go": true} {
		if _, err := os.Stat(filepath.Join(shadow, path)); (err == nil) != want {
			t.Errorf("%s in the shadow copy: %v, want %v", path, err == nil, want)
		}
	}
}
