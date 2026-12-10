package base

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// A file upstream deleted that is still on disk was not delivered (#1254).
func TestUpstreamMovedDeletedKeptOnDisk(t *testing.T) {
	origin := fixture.Committed(t, map[string]string{"a.go": "package a\n", "gone.go": "package a\n\nvar G = 1\n"})
	clone := filepath.Join(t.TempDir(), "clone")
	gitIn(t, origin, "clone", "-q", origin, clone)
	r := Record{Base: gitIn(t, clone, "rev-parse", "HEAD")}
	gitIn(t, origin, "rm", "-q", "gone.go")
	gitIn(t, origin, "commit", "-q", "-m", "delete")
	gitIn(t, clone, "pull", "-q", "--ff-only")
	fixture.WriteFile(t, filepath.Join(clone, "gone.go"), "package a\n\nvar G = 1\n")

	if _, files := r.UpstreamMoved(clone); files != nil {
		t.Errorf("UpstreamMoved files %v, want none", files)
	}
}
