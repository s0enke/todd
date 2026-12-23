package runner

import (
	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/testrun/cached"
)

// mapFiles is the store of the coverage maps in the project's cache dir.
type mapFiles struct{}

func (mapFiles) Nearest(root string, now covcache.Tree) (covcache.Cache, bool) {
	return covcache.Nearest(root, now)
}

func (mapFiles) Proven(root string) []covcache.Cache { return covcache.Proven(root) }

// refreshBase is RefreshBase on the map files, logged by c.
func refreshBase(c Config, root string, now covcache.Tree, staleOf func(covcache.Cache) cached.Staleness) (from covcache.Cache, stale cached.Staleness) {
	return cached.RefreshBase(mapFiles{}, c.LogLine, root, now, staleOf)
}

func (mapFiles) Save(root string, c covcache.Cache) error { return covcache.Save(root, c) }
