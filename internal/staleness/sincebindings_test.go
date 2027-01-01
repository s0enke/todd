package staleness

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// asksBindings is toy with the port for the bindings.
type asksBindings struct {
	toy.Toy
	lang.Binder
}

// ScanSince is unsure about a map from before the bindings (#2231) if the
// language has them: such a map is built again as a whole (Q165), and the tree
// of ScanSince has no bindings that would say so (#2361).
func TestScanSinceAMapFromBeforeTheBindings(t *testing.T) {
	root := t.TempDir()
	fixture.WriteFile(t, filepath.Join(root, "a_test.toy"), "test_one() {\n\t:\n}\n")
	for _, tc := range []struct {
		name string
		l    Shaper
		was  lang.Bindings
		ok   bool
	}{
		{"no bindings in the map", asksBindings{}, nil, false},
		{"bindings in the map", asksBindings{}, lang.Bindings{}, true},
		{"a language without bindings", toy.Toy{}, nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, ok := ScanSince(vcstest.Memory{T: t, Top: root}, root, tc.l, covermap.Tree{Bindings: tc.was}); ok != tc.ok {
				t.Errorf("ok %v, want %v", ok, tc.ok)
			}
		})
	}
}
