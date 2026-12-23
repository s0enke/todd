package runner

import (
	"github.com/s0enke/todd/internal/covcache"
)

// mapFiles is the store of the coverage maps in the project's cache dir.
type mapFiles struct{}

func (mapFiles) Nearest(root string, now covcache.Tree) (covcache.Cache, bool) {
	return covcache.Nearest(root, now)
}

func (mapFiles) Proven(root string) []covcache.Cache { return covcache.Proven(root) }

func (mapFiles) Save(root string, c covcache.Cache) error { return covcache.Save(root, c) }
