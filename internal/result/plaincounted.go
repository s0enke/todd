package result

import (
	"maps"
	"slices"

	"github.com/s0enke/todd/internal/lang"
)

// plainCounted is counted with each unit of units back that fails now, that
// Counted dropped as a pre-existing failure, and that passes plainly at the
// base: the map's failure of it came from coverage only (#118, #1514). at
// runs those units plainly at the base, once; one with no plain pass there
// (it fails, or a timeout leaves it no result) stays a pre-existing failure.
// A problem from at is the problem: todd can't tell which failures
// pre-existed.
func plainCounted(units, counted map[lang.UnitID]bool, at func([]lang.Unit) (map[lang.UnitID]bool, string)) (map[lang.UnitID]bool, string) {
	var dropped []lang.Unit
	for _, u := range slices.SortedFunc(maps.Keys(units), func(a, b lang.UnitID) int { return slices.Compare(a[:], b[:]) }) { // the same argv on every check
		if _, ok := counted[u]; !ok && !units[u] {
			dropped = append(dropped, lang.Unit{Package: u[0], Test: u[1]})
		}
	}
	if len(dropped) == 0 {
		return counted, ""
	}
	results, problem := at(dropped)
	if problem != "" {
		return nil, problem
	}
	for _, u := range dropped {
		if id := (lang.UnitID{u.Package, u.Test}); results[id] {
			counted[id] = false
		}
	}
	return counted, ""
}
