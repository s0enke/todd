package bracket

import (
	"os"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// Redo of a deletion fails though a later snapshot put the path in the
// store's index: it never removes a put-back file (roborev 1636).
func TestRedoOfADeletedPathAfterAnotherSnapshotFails(t *testing.T) {
	dir := fixture.Committed(t, map[string]string{"a.go": "package a\n"})
	s := store(t, dir)
	if err := s.Snapshot("call-1"); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(dir + "/a.go"); err != nil {
		t.Fatal(err)
	}
	c, err := s.Compare("call-1", fixture.IsGo)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.PutBack(c); err != nil {
		t.Fatal(err)
	}
	if err := s.Snapshot("call-2"); err != nil {
		t.Fatal(err)
	}

	if err := s.Redo(c); err == nil {
		t.Error("Redo = nil, want an error: a deletion is no Write")
	}
	if got := read(t, dir, "a.go"); got != "package a\n" {
		t.Errorf("a.go = %q, want it as put back", got)
	}
}
