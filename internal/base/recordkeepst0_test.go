package base

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/cachedir"
)

// A record that cannot be saved leaves T0 there: the map beside it is of
// T0's tree, and the next check must not take a later tree as T0 (#2080).
func TestSaveThatFailsKeepsT0(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir on macOS
	root := t.TempDir()
	if err := cachedir.Write(root, t0File, Record{Head: "first"}); err != nil {
		t.Fatal(err)
	}
	path, err := cachedir.Path(root, recordFile)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(path, "in the way"), 0o755); err != nil { // no file can take a directory's place
		t.Fatal(err)
	}

	if Save(root, Record{Head: "next"}) == nil {
		t.Fatal("the record is saved, want an error")
	}

	if t0, ok := cachedir.Read[Record](root, t0File); !ok || t0.Head != "first" {
		t.Errorf("T0 %+v (%v), want the one that was there", t0, ok)
	}
}
