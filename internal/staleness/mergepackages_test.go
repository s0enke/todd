package staleness

import (
	"maps"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
)

// The map's packages are those it has units of, or the last run listed
// (#821): a package the project lost leaves with its last unit, one without
// tests stays while runs list it, and one a partial run left out keeps its
// units and stays.
func TestMergeKeepsThePackagesItKnows(t *testing.T) {
	unit := func(pkg string) lang.Unit { return lang.Unit{Package: pkg, Test: "T"} }
	for name, c := range map[string]struct {
		old, rerun lang.CoverageMap
		whole      []string
		want       map[string]string
	}{
		"unlisted, no units": {
			lang.CoverageMap{Packages: map[string]string{"a": "a", "gone": "gone"}},
			lang.CoverageMap{Units: []lang.Unit{unit("a")}, Packages: map[string]string{"a": "a"}},
			nil, map[string]string{"a": "a"},
		},
		"listed, no units": {
			lang.CoverageMap{Packages: map[string]string{"a": "a"}},
			lang.CoverageMap{Units: []lang.Unit{unit("a")}, Packages: map[string]string{"a": "a", "untested": "untested"}},
			nil, map[string]string{"a": "a", "untested": "untested"},
		},
		"unlisted, with units": {
			lang.CoverageMap{Units: []lang.Unit{unit("a"), unit("kept")}, Packages: map[string]string{"a": "a", "kept": "kept"}},
			lang.CoverageMap{Units: []lang.Unit{unit("a")}, Packages: map[string]string{"a": "a"}},
			nil, map[string]string{"a": "a", "kept": "kept"},
		},
		"deleted: its units go in the same merge": {
			covermap.Forget(lang.CoverageMap{Units: []lang.Unit{unit("a"), unit("gone")}, Packages: map[string]string{"a": "a", "gone": "gone"}}, []lang.Unit{{Package: "gone"}}),
			lang.CoverageMap{Packages: map[string]string{"a": "a"}},
			[]string{"gone"}, map[string]string{"a": "a"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			got := covermap.Merge(c.old, c.rerun, c.whole...)

			if !maps.Equal(got.Packages, c.want) {
				t.Errorf("packages %v, want %v", got.Packages, c.want)
			}
		})
	}
}
