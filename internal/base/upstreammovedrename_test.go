package base

import (
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// A file upstream renamed is delivered under both names: the old one is
// gone from the new base and from disk alike (#1254).
func TestUpstreamMovedRename(t *testing.T) {
	m, revs := vcstest.State{
		Tracked:  []string{"new.go"},
		Content:  map[string]string{"new.go": "package a\n\nvar A = 1\n"},
		Earlier:  map[string]string{"old.go": "package a\n\nvar A = 1\n"},
		Upstream: vcstest.HeadRev,
	}.Memory(t, "/repo")
	r := Record{Base: revs.Earlier}

	_, files := r.UpstreamMoved(m, "/repo")

	if want := []string{"new.go", "old.go"}; !reflect.DeepEqual(files, want) {
		t.Errorf("UpstreamMoved files %v, want %v", files, want)
	}
}
