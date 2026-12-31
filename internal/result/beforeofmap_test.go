package result

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
)

// The before-state of an edit leaves the map of the last green's own tree,
// here T0's, for the check's later readers, on a clean tree and on a dirty
// one (#1422).
func TestBeforeOfMapsTheLastGreen(t *testing.T) {
	for name, onDisk := range map[string]string{"a clean tree": toyTest, "a red tree": toyFailing} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
			root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTest})
			base.Of(git.Adapter{}, toy.Toy{}, root) // todd's first check: T0
			fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), onDisk)
			c := config()
			c.T0 = true

			_, problem := BeforeOf(git.Adapter{}, toy.Toy{}, c, root, map[string]string{"calc.toy": toySub})

			m, ok := covcache.Read[covermap.Cache](root, "last-green-map.json")
			if problem != "" || !ok || !m.Tree.Holds("calc_test.toy", []byte(toyTest)) || len(m.Map.Units) != 1 || m.Map.Units[0].Failed {
				t.Errorf("got %q, the map (%v) of units %v; want T0's, with test_add passed", problem, ok, m.Map.Units)
			}
		})
	}
}
