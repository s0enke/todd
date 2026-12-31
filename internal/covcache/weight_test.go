package covcache

import (
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
)

// A run asks for each unit of the map that its units cover, and for each of
// its units that the map does not know (Q140): a whole package counts its
// units, a table its data sets, a repeat nothing. No units at all is none,
// nil is every unit.
func TestWeight(t *testing.T) {
	unit := func(pkg, test string) lang.Unit { return lang.Unit{Package: pkg, Test: test} }
	m := lang.CoverageMap{Units: []lang.Unit{unit("a", "tab"), unit("a", "tab/x"), unit("a", "table"), unit("b", "tab")}}
	for _, c := range []struct {
		name  string
		units []lang.Unit
		want  int
	}{
		{"every unit", nil, 4},
		{"none", []lang.Unit{}, 0},
		{"a table and its data set", []lang.Unit{unit("a", "tab")}, 2},
		{"a data set", []lang.Unit{unit("a", "tab/x")}, 1},
		{"a whole package", []lang.Unit{unit("a", "")}, 3},
		{"one twice", []lang.Unit{unit("b", "tab"), unit("b", "tab")}, 1},
		{"a new test beside a known one", []lang.Unit{unit("b", "new"), unit("b", "tab")}, 2},
	} {
		if got := covermap.Weight(c.units, m); got != c.want {
			t.Errorf("%s: weight %d, want %d", c.name, got, c.want)
		}
	}
}

// A run is wide if it asks for more than 1 in 100 of the units (Q140).
func TestWide(t *testing.T) {
	for _, c := range []struct {
		asks, total int
		want        bool
	}{{0, 0, false}, {1, 100, false}, {1, 99, true}, {2, 200, false}, {2, 199, true}} {
		if got := covermap.Wide(c.asks, c.total); got != c.want {
			t.Errorf("%d of %d: wide %v, want %v", c.asks, c.total, got, c.want)
		}
	}
}
