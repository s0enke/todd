package base

import (
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// In a project that is a subdirectory of its repo, the files upstream
// delivered are named from the project's root, as the record's are, and
// only its own count (#1254).
func TestUpstreamMovedSubdirectory(t *testing.T) {
	m, revs := vcstest.State{
		Tracked:  []string{"sub/a.go", "top.go"},
		Earlier:  map[string]string{"sub/a.go": "package a\n", "top.go": "package top\n"},
		Upstream: vcstest.HeadRev,
	}.Memory(t, "/repo")
	r := Record{Base: revs.Earlier}

	_, files := r.UpstreamMoved(m, "/repo/sub")

	if want := []string{"a.go"}; !reflect.DeepEqual(files, want) {
		t.Errorf("UpstreamMoved files %v, want %v", files, want)
	}
}
