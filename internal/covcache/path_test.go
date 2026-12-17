package covcache

import (
	"os"
	"testing"
)

// Path is where a file of the project's cache lives, for one written
// beside the cache, not through it (the Bash bracket's store, #1468).
func TestPathIsWhereTheCacheKeepsAFile(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // macOS: ~/Library/Caches
	root := t.TempDir()
	if err := Write(root, "x.json", 1); err != nil {
		t.Fatal(err)
	}

	path, err := Path(root, "x.json")

	if _, statErr := os.Stat(path); err != nil || statErr != nil {
		t.Errorf("Path = %q (%v): no file there (%v)", path, err, statErr)
	}
}
