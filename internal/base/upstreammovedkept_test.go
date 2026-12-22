package base

import (
	"testing"

	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// A file upstream deleted that is still on disk was not delivered (#1254).
func TestUpstreamMovedDeletedKeptOnDisk(t *testing.T) {
	m, revs := vcstest.State{
		Tracked:   []string{"a.go"},
		Untracked: []string{"gone.go"},
		Content:   map[string]string{"gone.go": "package a\n\nvar G = 1\n"},
		Earlier:   map[string]string{"a.go": "a.go\n", "gone.go": "package a\n\nvar G = 1\n"},
		Upstream:  vcstest.HeadRev,
	}.Memory(t, "/repo")
	r := Record{Base: revs.Earlier}

	if _, files := r.UpstreamMoved(m, "/repo"); files != nil {
		t.Errorf("UpstreamMoved files %v, want none", files)
	}
}
