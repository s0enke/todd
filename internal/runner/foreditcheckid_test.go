package runner

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// A check's id is its start, to the nanosecond (#802): every line it logs
// joins to its own.
func TestForEditGivesTheCheckAnID(t *testing.T) {
	before := time.Now().Round(0)

	got := ForEdit(vcstest.Memory{NoRepo: true}, Config{}, nil, "proj")

	after := time.Now().Round(0)
	at, err := time.Parse(time.RFC3339Nano, got.CheckID)
	if err != nil || at.Before(before) || at.After(after) {
		t.Errorf("check id %q (%v), want the start between %v and %v", got.CheckID, err, before, after)
	}
}
