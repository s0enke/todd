package cached

import (
	"testing"

	"github.com/s0enke/todd/internal/cachedir"
)

// A broken file beside the record of the last green is no map: a reader then
// takes the map of HEAD (#194).
func TestABrokenLastGreenIsNoMap(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // macOS: UserCacheDir ignores XDG
	root := t.TempDir()
	if err := cachedir.Write(root, lastGreen, "not a map"); err != nil {
		t.Fatal(err)
	}

	if m, ok := (Files{}).LastGreen(root); ok {
		t.Errorf("got the map %v, want none", m)
	}
}
