package main

import (
	"path/filepath"
	"testing"
)

// No counters, no covdata run (#1740): most tests start no child process,
// and a run of covdata for each would cost more than many of the tests. A
// folder that cannot be read is still an error.
func TestBlocksOfNoCounters(t *testing.T) {
	t.Setenv("PATH", "") // no go: a covdata run would fail
	empty := t.TempDir()
	if got, err := blocks(&unit{}, empty, nil); got != nil || err != nil {
		t.Errorf("blocks of an empty folder: %v, %v, want none", got, err)
	}
	if _, err := blocks(&unit{}, filepath.Join(empty, "gone"), nil); err == nil {
		t.Error("blocks of a folder that is not there: no error")
	}
}
