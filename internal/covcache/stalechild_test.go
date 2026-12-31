package covcache

import (
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

// A map from before Block.Child does not say what child processes ran, and
// a test that does not run again would keep "none" for good (#1740): it is
// rebuilt whole, once, on the same tree too. A map of today's Scan is not.
func TestStaleMapFromBeforeChild(t *testing.T) {
	now, err := staleness.Scan(git.Adapter{}, t.TempDir(), shapes{})
	if err != nil {
		t.Fatal(err)
	}
	old := now
	old.Children = false
	for _, c := range []struct {
		name string
		was  covermap.Tree
		all  bool
	}{
		{"a map from before Child", old, true},
		{"a map of today", now, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, all := staleness.StaleThrough(covermap.Cache{Tree: c.was}, now, "", func([]lang.Line) (map[lang.Line]lang.Stand, error) { return nil, nil })

			if all != c.all {
				t.Errorf("rebuild the map: %v, want %v", all, c.all)
			}
		})
	}
}
