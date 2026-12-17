package base

import "testing"

// The first wide rerun since the last green is the first; the next is not;
// a saved record (a new last green) starts the phase over (#1447).
func TestFirstWide(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := t.TempDir()

	first, again := FirstWide(root), FirstWide(root)
	if err := Save(root, Record{}); err != nil {
		t.Fatal(err)
	}
	after := FirstWide(root)

	if !first || again || !after {
		t.Errorf("first %v, again %v, after a green %v; want true, false, true", first, again, after)
	}
}
