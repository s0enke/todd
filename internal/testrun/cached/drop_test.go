package cached

import (
	"testing"

	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/covermap"
)

// Drop deletes the cache of the project at root, and no other's (#383).
func TestDrop(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // macOS: ~/Library/Caches
	root, other := t.TempDir(), t.TempDir()
	for _, r := range []string{root, other} {
		if err := (Files{}).Save(r, covermap.Taken{}); err != nil {
			t.Fatal(err)
		}
	}

	cachedir.Drop(root)

	if _, ok := (Files{}).Latest(root); ok {
		t.Error("the dropped project's cache is still there")
	}
	if _, ok := (Files{}).Latest(other); !ok {
		t.Error("the other project's cache is gone")
	}
}
