package staleness

import (
	"maps"
	"slices"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
)

// Reorder is what the imports between the linked packages say about a kept
// map (#2233).
type Reorder struct {
	Stale   []lang.Unit         // the packages whose tests may see another order of initialization, each whole
	Orders  map[string][]string // the orders known for the tree now
	Unknown map[string]string   // why there was no order to compare, for each package in Stale without one
}

// Reordered compares the order of initialization of the tests of each package
// in c with that of the tree now. listed is the adapter's ParseDeps of that
// tree, and edges its hash of the imports for each package with tests. order
// gives the order of a package, nil for none: it costs a build, so only a
// package whose hash changed is asked. A package with another set of linked
// packages is left out: Relinked runs its tests.
func Reordered(c covermap.Cache, listed map[string][]string, edges map[string]string, order func(pkg string) []string) Reorder {
	r := Reorder{Orders: map[string][]string{}, Unknown: map[string]string{}}
	for _, pkg := range slices.Sorted(maps.Keys(edges)) {
		if known, ok := c.Deps[pkg]; !ok || !slices.Equal(set(listed[pkg]), set(known)) {
			continue
		}
		stored, now := c.Orders[pkg], c.Orders[pkg]
		switch hash, ok := c.Edges[pkg]; {
		case !ok:
			now = nil
			r.Unknown[pkg] = noEdgeHash
		case hash != edges[pkg]:
			now = order(pkg)
			if now == nil {
				r.Unknown[pkg] = noAnswer
			} else if stored == nil {
				r.Unknown[pkg] = noStoredOrder
			}
		}
		if now != nil {
			r.Orders[pkg] = now
		}
		if r.Unknown[pkg] != "" || !slices.Equal(stored, now) {
			r.Stale = append(r.Stale, lang.Unit{Package: pkg})
		}
	}
	return r
}

// noEdgeHash is a value of Reorder.Unknown: the kept map has no hash, it is
// from before it.
const noEdgeHash = "no-edge-hash"

// noStoredOrder is a value of Reorder.Unknown: the hash changed, and the kept
// map has no order.
const noStoredOrder = "no-stored-order"

// noAnswer is a value of Reorder.Unknown: the hash changed, and the adapter
// gave no order.
const noAnswer = "no-answer"
