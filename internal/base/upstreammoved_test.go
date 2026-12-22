package base

import (
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// When the upstream base under the record moved, the files upstream
// delivered are those changed between the bases whose content is the new
// base's blob; one the cycle changed after is not (#1254).
func TestUpstreamMoved(t *testing.T) {
	m, revs := vcstest.State{
		Tracked:  []string{"a.go", "b.go", "c.go"},
		Earlier:  map[string]string{"a.go": "package a\n", "b.go": "package b\n", "c.go": "c.go\n"},
		Disk:     map[string]string{"b.go": "package b\n\nvar B = 2\n"},
		Upstream: vcstest.HeadRev,
	}.Memory(t, "/repo")
	r := Record{Base: revs.Earlier}

	base, files := r.UpstreamMoved(m, "/repo")

	if base != revs.Head || !reflect.DeepEqual(files, []string{"a.go"}) {
		t.Errorf("UpstreamMoved = %q, %v; want %q, [a.go]", base, files, revs.Head)
	}
}

// Without an upstream, or without a stored base, nothing moved (#1254).
func TestUpstreamMovedWithout(t *testing.T) {
	m, revs := vcstest.State{Tracked: []string{"a.go"}}.Memory(t, "/repo")
	for _, r := range []Record{{Base: revs.Head}, {}} {
		if base, files := r.UpstreamMoved(m, "/repo"); base != "" || files != nil {
			t.Errorf("record base %q: UpstreamMoved = %q, %v; want nothing", r.Base, base, files)
		}
	}
}
