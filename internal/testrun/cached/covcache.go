// Package covcache keeps the coverage map between checks and says which of
// its units must run again after the code changed (#145).
package cached

import (
	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/covermap"
)

// LoadHead reads the map of git HEAD (#194), kept apart from the latest map
// so checks of a dirty tree compare with HEAD.
func LoadHead(root string) (c covermap.Cache, ok bool) {
	return cachedir.Read[covermap.Cache](root, "head-map.json")
}

// SaveHead writes c as the map of git HEAD.
func SaveHead(root string, c covermap.Cache) error {
	return cachedir.Write(root, "head-map.json", c)
}
