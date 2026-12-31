package runner

import (
	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/covermap"
)

// mapFiles is the store of the coverage maps in the project's cache dir.
type mapFiles struct{}

func (mapFiles) Nearest(root string, now covermap.Tree) (covermap.Taken, bool) {
	return covcache.Nearest(root, now)
}

func (mapFiles) Proven(root string) []covermap.Taken { return covcache.Proven(root) }

func (mapFiles) Save(root string, c covermap.Taken) error { return covcache.Save(root, c) }
