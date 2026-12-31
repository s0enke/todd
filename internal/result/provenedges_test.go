package result

import (
	"maps"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// edged is toy with the hashes of the imports for each package.
type edged struct {
	toy.Toy
	hashes map[string]string
}

func (l edged) ParseImportEdges([]byte) (map[string]string, error) { return l.hashes, nil }

// The hash and the order that a proven map has for a package are those that
// all its results of the package were made with (#2233): the chosen map's if
// the hash did not change, the hash of now if the package ran whole, and none
// if only a part of it ran or nothing of it. The order that a run had is not known.
// An order of another environment is not taken, and a package without an order
// (unasked) gets none.
func TestSaveProvenKeepsTheOrderOfItsResults(t *testing.T) {
	order := []string{"dep"}
	from := covermap.Taken{
		Map:    lang.CoverageMap{Units: []lang.Unit{{Package: "same", Test: "test_a"}}, Packages: map[string]string{"same": "same"}},
		Edges:  map[string]string{"same": "1", "whole": "1", "part": "1", "wholesame": "1", "unasked": "1"},
		Orders: map[string][]string{"same": order, "whole": order, "part": order, "wholesame": order},
	}
	l := edged{hashes: map[string]string{"same": "1", "whole": "2", "part": "2", "wholesame": "1", "unasked": "1", "new": "1"}}
	for _, c := range []struct {
		name   string
		units  []lang.Unit
		env    string
		edges  map[string]string
		orders map[string][]string
	}{
		{"some units", []lang.Unit{{Package: "whole"}, {Package: "wholesame"}, {Package: "part", Test: "test_a"}}, "",
			map[string]string{"same": "1", "whole": "2", "wholesame": "1", "unasked": "1"}, map[string][]string{"same": order, "wholesame": order}},
		{"every unit", nil, "", l.hashes, map[string][]string{"same": order, "wholesame": order}},
		{"another environment", nil, "go2", l.hashes, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			root, _ := toyProject(t)
			ran := []lang.Unit{{Package: "whole", Test: "test_a"}}
			list := func() ([]byte, int, bool, error) { return nil, 0, false, nil }

			why := saveProven(runwire.Kept, l, list, root, covermap.Tree{Environment: c.env}, choice{units: c.units, from: from}, ran, lang.CoverageMap{Units: ran, Packages: from.Map.Packages})

			proven := runwire.Kept.Proven(root)
			if why != "" || len(proven) != 1 {
				t.Fatalf("%d proven maps (%q), want 1", len(proven), why)
			}
			if got := proven[0]; !maps.Equal(got.Edges, c.edges) || !reflect.DeepEqual(got.Orders, c.orders) {
				t.Errorf("edges %v and orders %v, want %v and %v", got.Edges, got.Orders, c.edges, c.orders)
			}
		})
	}
}
