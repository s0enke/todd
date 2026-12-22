package main

import (
	"os"
	"path/filepath"
	"testing"
)

// A unit whose counters have no folder to go to does not run: its blocks
// would be missing in the map (#1740).
func TestRanNeedsTheCounterFolders(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	u := &unit{Test: "TestX", binary: "/bin/true", dir: t.TempDir()}
	if err := ran(u, filepath.Join(file, "0"), "1m", nil); err == nil || u.Elapsed != 0 {
		t.Errorf("ran: %v after %v, want an error and no run", err, u.Elapsed)
	}
}
