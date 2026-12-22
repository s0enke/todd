package git

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
)

// A tracked file rewritten in place with the same size in the second of
// its index entry (#1776) is in the snapshot as on disk, though the
// snapshot is taken in a later second: git compares such an entry by
// content, as it does on the agent's index. The test sets the times
// itself: the entry's, the file's and the agent's index's are one second
// in the past, so the copy of the index is made in a later one.
// core.trustctime is off, so the ctime the rewrite sets does not show the
// change: only the content can.
func TestSnapshotHoldsASameSizeChangeInTheSecondOfItsIndexEntry(t *testing.T) {
	dir := fixture.Committed(t, map[string]string{"a.go": "package a\n// a\n"})
	fixture.GitRaw(t, dir, "config", "core.trustctime", "false")
	then := time.Unix(1_600_000_000, 0)
	file := filepath.Join(dir, "a.go")
	if err := os.Chtimes(file, then, then); err != nil {
		t.Fatal(err)
	}
	fixture.GitRaw(t, dir, "add", "a.go")
	if err := os.Chtimes(filepath.Join(dir, ".git", "index"), then, then); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFiles(t, dir, map[string]string{"a.go": "package a\n// b\n"})
	if err := os.Chtimes(file, then, then); err != nil {
		t.Fatal(err)
	}
	s := store(t, dir)
	if err := s.Snapshot("call-1"); err != nil {
		t.Fatal(err)
	}
	c, err := s.Compare("call-1", fixture.IsGo)
	if err != nil {
		t.Fatal(err)
	}

	got, err := s.File(c.Before, "a.go")

	if err != nil || string(got) != "package a\n// b\n" {
		t.Errorf("snapshot's a.go = %q (%v), want the content on disk, b", got, err)
	}
}
