package cached

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/cachedir"
)

// A reader does not wait for another one (#2080): if it did, the inner one
// would never end.
func TestReadersShareTheLock(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // macOS: UserCacheDir ignores XDG_CACHE_HOME
	root := t.TempDir()
	if err := (Files{}).Save(root, treeOf("a")); err != nil {
		t.Fatal(err)
	}
	both := false
	reading(root, func() { reading(root, func() { both = true }) })
	if !both {
		t.Error("the second reader did not read")
	}
}

// The first save makes the project's cache dir and the lock with the usual
// modes, as the umask leaves them (#2080).
func TestTheLockHasTheUsualModes(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // macOS: UserCacheDir ignores XDG_CACHE_HOME
	root, usual := t.TempDir(), t.TempDir()
	dir, file := filepath.Join(usual, "dir"), filepath.Join(usual, "file")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := (Files{}).Save(root, treeOf("a")); err != nil {
		t.Fatal(err)
	}
	lock, err := cachedir.Path(root, "maps.lock")
	if err != nil {
		t.Fatal(err)
	}
	for made, like := range map[string]string{lock: file, filepath.Dir(lock): dir} {
		got, err := os.Stat(made)
		if err != nil {
			t.Fatal(err)
		}
		want, err := os.Stat(like)
		if err != nil {
			t.Fatal(err)
		}
		if got.Mode() != want.Mode() {
			t.Errorf("%s has the mode %v, want %v", made, got.Mode(), want.Mode())
		}
	}
}
