package covcache

import "testing"

// Remove deletes one file of a project's cache and leaves the others.
func TestRemove(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // macOS: ~/Library/Caches
	root := t.TempDir()
	for _, name := range []string{"gone.json", "kept.json"} {
		if err := Write(root, name, 1); err != nil {
			t.Fatal(err)
		}
	}

	Remove(root, "gone.json")

	_, gone := Read[int](root, "gone.json")
	_, kept := Read[int](root, "kept.json")
	if gone || !kept {
		t.Errorf("gone.json there %v, kept.json there %v; want only kept.json", gone, kept)
	}
}
