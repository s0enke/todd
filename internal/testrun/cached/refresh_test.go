package cached

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
)

// sized is a map a test keeps: its name, how many units it has and how many
// of them it leaves stale, or every.
type sized struct {
	name         string
	units, stale int
	every        bool
}

// cache is m as a coverage map, its units named after it.
func (m sized) cache() covermap.Taken {
	var c covermap.Taken
	for i := range m.units {
		c.Map.Units = append(c.Map.Units, lang.Unit{Package: "p", Test: fmt.Sprintf("%s%d", m.name, i)})
	}
	return c
}

// staleness is what m leaves stale: its first units.
func (m sized) staleness() leftStale {
	if m.every {
		return leftStale{every: true}
	}
	return leftStale{units: m.cache().Map.Units[:m.stale]}
}

// sizedMaps is a store of kept, none if it is nil, and proven.
type sizedMaps struct {
	kept   *sized
	proven []sized
}

func (s sizedMaps) Nearest(string, covermap.Tree) (covermap.Taken, bool) {
	if s.kept == nil {
		return covermap.Taken{}, false
	}
	return s.kept.cache(), true
}

func (s sizedMaps) Proven(string) (proven []covermap.Taken) {
	for _, p := range s.proven {
		proven = append(proven, p.cache())
	}
	return proven
}

func (s sizedMaps) NearestProven(root string, _ covermap.Tree) []covermap.Taken {
	return s.Proven(root)
}

// staleOf finds the map of the store that from is, and what it leaves.
func (s sizedMaps) staleOf(from covermap.Taken) leftStale {
	for _, m := range s.proven {
		if reflect.DeepEqual(m.cache(), from) {
			return m.staleness()
		}
	}
	if s.kept == nil {
		return leftStale{every: true}
	}
	return s.kept.staleness()
}

// No stale units, as staleness.StaleWith gives them (nil), are none of the
// map's; every unit is all of them.
func TestStalenessSizeOfNoUnits(t *testing.T) {
	from := sized{name: "kept", units: 2}.cache()
	if none, every := (leftStale{}).size(from), (leftStale{every: true}).size(from); none != 0 || every != 2 {
		t.Errorf("no units: %d, every unit: %d; want 0 and 2", none, every)
	}
}

// The refresh starts from the nearest kept map or, its gate open, from the
// proven map that leaves strictly fewer stale units (#1769, Q140). The gate
// is open above 1 in 100. A proven map that leaves every unit is no base.
func TestRefreshBasePicksTheMap(t *testing.T) {
	for _, c := range []struct {
		name   string
		kept   *sized
		proven []sized // newest first
		want   *sized  // nil: no map
		row    string  // the log line, "" for none
	}{
		{"1 in 100: gate closed", &sized{"kept", 100, 1, false}, []sized{{"a", 2, 0, false}}, &sized{"kept", 100, 1, false}, "map refresh [gate closed picked kept kept 1 proven []]"},
		{"1 in 99: gate open", &sized{"kept", 99, 1, false}, nil, &sized{"kept", 99, 1, false}, "map refresh [gate open picked kept kept 1 proven []]"},
		{"nothing stale", &sized{"kept", 2, 0, false}, []sized{{"a", 2, 0, false}}, &sized{"kept", 2, 0, false}, ""},
		{"no kept map", nil, []sized{{"a", 2, 0, false}}, nil, ""},
		{"a proven map with nothing stale", &sized{"kept", 4, 2, false}, []sized{{"a", 9, 0, false}}, &sized{"a", 9, 0, false}, "map refresh [gate open picked proven kept 2 proven [0]]"},
		{"the fewest of three", &sized{"kept", 4, 4, false}, []sized{{"a", 4, 3, false}, {"b", 4, 1, false}, {"c", 4, 2, false}}, &sized{"b", 4, 1, false}, "map refresh [gate open picked proven kept 4 proven [3 1 2]]"},
		{"a tie with the kept map", &sized{"kept", 4, 2, false}, []sized{{"a", 4, 2, false}}, &sized{"kept", 4, 2, false}, "map refresh [gate open picked kept kept 2 proven [2]]"},
		{"a tie of proven maps: the newest", &sized{"kept", 4, 2, false}, []sized{{"a", 4, 1, false}, {"b", 4, 1, false}}, &sized{"a", 4, 1, false}, "map refresh [gate open picked proven kept 2 proven [1 1]]"},
		{"a proven map that leaves every unit", &sized{"kept", 4, 3, false}, []sized{{"a", 1, 0, true}, {"b", 4, 1, false}}, &sized{"b", 4, 1, false}, "map refresh [gate open picked proven kept 3 proven [1]]"},
		{"a kept map that leaves every unit", &sized{"kept", 3, 0, true}, []sized{{"a", 4, 2, false}}, &sized{"a", 4, 2, false}, "map refresh [gate open picked proven kept 3 proven [2]]"},
	} {
		t.Run(c.name, func(t *testing.T) {
			store, row := sizedMaps{c.kept, c.proven}, ""
			log := func(msg string, args ...any) {
				if args[0] == "ms" {
					args = args[2:]
				}
				row += fmt.Sprint(msg, " ", args)
			}

			from, stale := refreshStart(store, lined(log), "/root", covermap.Tree{}, store.staleOf)

			want, left := covermap.Taken{}, leftStale{every: true}
			if c.want != nil {
				want, left = c.want.cache(), c.want.staleness()
			}
			if !reflect.DeepEqual(from, want) || !reflect.DeepEqual(stale, left) {
				t.Errorf("from %v with %v stale, want %v with %v", from.Map.Units, stale, want.Map.Units, left)
			}
			if row != c.row {
				t.Errorf("log %q, want %q", row, c.row)
			}
		})
	}
}
