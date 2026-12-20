package runner

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// A removal that sorts after a write still goes first: here the write goes
// through a link to the removed file, and sorted order would remove what
// it wrote (roborev 2125).
func TestShadowWithRemovesBeforeAnyWrite(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"z": "new\n"})
	if err := os.Symlink("z", filepath.Join(root, "flag")); err != nil {
		t.Fatal(err)
	}
	shadow, problem := ShadowWith(root, map[string]string{"flag": "old\n", "z": Removed})
	t.Cleanup(func() { _ = os.RemoveAll(shadow) })
	b, err := os.ReadFile(filepath.Join(shadow, "flag"))
	if problem != "" || err != nil || string(b) != "old\n" {
		t.Fatalf("problem %q, flag %q, %v; want flag set back", problem, b, err)
	}
}
