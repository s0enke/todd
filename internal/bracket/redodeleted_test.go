package bracket

import (
	"os"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// A deleted path is no Write: Redo of it fails, and the put-back file
// stays (roborev 1630).
func TestRedoOfADeletedPathFails(t *testing.T) {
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

	if err := s.Redo(c); err == nil {
		t.Error("Redo = nil, want an error: a deletion is no Write")
	}
	if got := read(t, dir, "a.go"); got != "package a\n" {
		t.Errorf("a.go = %q, want it as put back", got)
	}
}
