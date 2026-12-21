package bracket

import (
	"github.com/s0enke/todd/internal/fixture"
	"testing"
)

// Redo reads the tree after the call, never the store's index: with that
// tree gone it fails and leaves the put-back content (roborev 1630).
func TestRedoWithABadTreeAfterFails(t *testing.T) {
	dir := fixture.Committed(t, map[string]string{"a.go": "package a\n"})
	s := store(t, dir)
	if err := s.Snapshot("call-1"); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFiles(t, dir, map[string]string{"a.go": "package a\n\n// by bash\n"})
	c, err := s.Compare("call-1", fixture.IsGo)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.PutBack(c); err != nil {
		t.Fatal(err)
	}
	c.After = "0000000000000000000000000000000000000001"

	if err := s.Redo(c); err == nil {
		t.Error("Redo = nil, want an error: the tree after is gone")
	}
	if got := read(t, dir, "a.go"); got != "package a\n" {
		t.Errorf("a.go = %q, want it as put back", got)
	}
}
