package runner

import (
	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
)

// Staleness is what a map leaves to run again for a tree, as
// covcache.StaleWith says it.
type Staleness struct {
	Units []lang.Unit
	By    map[string]int
	Every bool
}

// size is how many units of from's map a run of s asks for.
func (s Staleness) size(from covcache.Cache) int {
	if !s.Every && len(s.Units) == 0 {
		return 0 // no units are none here, not all
	}
	return covcache.Weight(s.Units, from.Map)
}

// Store keeps the coverage maps of the project at root: Nearest is the kept
// map with the fewest changed files to now, false if there is none, and
// Proven are the proven maps, newest first (Q140).
type Store interface {
	Nearest(root string, now covcache.Tree) (covcache.Cache, bool)
	Proven(root string) []covcache.Cache
}

// RefreshBase is the map the coverage map refresh of now starts from, and
// what it leaves stale: the nearest kept map of root or, its gate open, the
// proven map with the fewest stale units, if it has fewer (#1769, Q140). The
// gate is open if the kept map's are more than 1 in 100 of its units. The
// log says how many each map leaves; nothing if the kept map leaves none.
// Without a kept map every unit is stale and no proven map is read.
func RefreshBase(maps Store, log func(msg string, args ...any), root string, now covcache.Tree, staleOf func(covcache.Cache) Staleness) (from covcache.Cache, stale Staleness) {
	from, _ = maps.Nearest(root, now) // none yet: every unit is stale
	stale = staleOf(from)
	kept := stale.size(from)
	if kept == 0 {
		return from, stale
	}
	gate, picked, proven := "closed", "kept", []int{}
	if covcache.Wide(kept, len(from.Map.Units)) {
		gate = "open"
		fewest := kept
		for _, p := range maps.Proven(root) {
			s := staleOf(p)
			if s.Every {
				continue // it cannot answer, such as one of another environment
			}
			n := s.size(p)
			proven = append(proven, n)
			if n < fewest {
				fewest, picked = n, "proven"
				from, stale = p, s
			}
		}
	}
	log("map refresh", "gate", gate, "picked", picked, "kept", kept, "proven", proven)
	return from, stale
}

// mapFiles is the store of the coverage maps in the project's cache dir.
type mapFiles struct{}

func (mapFiles) Nearest(root string, now covcache.Tree) (covcache.Cache, bool) {
	return covcache.Nearest(root, now)
}

func (mapFiles) Proven(root string) []covcache.Cache { return covcache.Proven(root) }

// refreshBase is RefreshBase on the map files, logged by c.
func refreshBase(c Config, root string, now covcache.Tree, staleOf func(covcache.Cache) Staleness) (from covcache.Cache, stale Staleness) {
	return RefreshBase(mapFiles{}, c.LogLine, root, now, staleOf)
}
