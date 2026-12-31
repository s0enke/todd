// Package covcache keeps the taken maps between checks, in files in the
// user's cache dir (#145).
package covcache

import (
	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/covermap"
)

// LoadHead reads the map of git HEAD (#194), kept apart from the latest map
// so checks of a dirty tree compare with HEAD.
func LoadHead(root string) (c covermap.Taken, ok bool) {
	return cachedir.Read[covermap.Taken](root, "head-map.json")
}

// SaveHead writes c as the map of git HEAD.
func SaveHead(root string, c covermap.Taken) error {
	return cachedir.Write(root, "head-map.json", c)
}
