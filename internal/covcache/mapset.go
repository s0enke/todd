package covcache

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"slices"

	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/covermap"
)

// keptMaps is how many trees' maps a project keeps (#763): after a denied
// edit, the map of the tree before it is still there.
const keptMaps = 3

// index lists the kept maps, newest first, with their trees' file hashes,
// so Nearest picks one without reading every map. legacy is the one map
// older versions kept: without an index, it is the only one.
const (
	index  = "maps.json"
	legacy = "coverage-map.json"
)

// entry is a kept map: its file in the cache dir and its tree's files.
type entry struct {
	File  string
	Files map[string]string
}

// entries are the kept maps of the project at root, newest first.
func entries(root string) []entry {
	if idx, ok := cachedir.Read[[]entry](root, index); ok {
		return idx
	}
	return []entry{{File: legacy}}
}

// Load reads the latest map of the project at root; ok is false if there
// is none or it cannot be read.
func Load(root string) (c covermap.Cache, ok bool) {
	return cachedir.Read[covermap.Cache](root, entries(root)[0].File)
}

// Nearest reads the kept map whose tree differs from now in the fewest
// files, the newest of those (#763). Each map is of its own tree, so any
// is sound; the nearest has the fewest units to run again.
func Nearest(root string, now covermap.Tree) (c covermap.Cache, ok bool) {
	best := slices.MinFunc(entries(root), func(a, b entry) int {
		return cmp.Compare(differing(a.Files, now.Files), differing(b.Files, now.Files))
	})
	return cachedir.Read[covermap.Cache](root, best.File)
}

// differing counts the paths whose hash differs between a and b, or that
// one of them lacks.
func differing(a, b map[string]string) (n int) {
	for p, h := range a {
		if b[p] != h {
			n++
		}
	}
	for p := range b {
		if _, ok := a[p]; !ok {
			n++
		}
	}
	return n
}

// Save writes c as the latest map of the project at root, keeping the
// maps of the trees before it up to keptMaps and removing the oldest. Two
// checks saving at once: the last index wins and may drop the other's
// map, which only costs a map run.
func Save(root string, c covermap.Cache) error {
	b, _ := json.Marshal(c.Tree.Files) // sorted keys: one name per tree
	sum := sha256.Sum256(b)
	name := "map-" + hex.EncodeToString(sum[:]) + ".json"
	if err := cachedir.Write(root, name, c); err != nil {
		return err
	}
	idx := []entry{{File: name, Files: c.Tree.Files}}
	was, _ := cachedir.Read[[]entry](root, index) // older versions' map stays out: Nearest no longer reads it
	for _, e := range was {
		switch {
		case e.File == name:
		case len(idx) < keptMaps:
			idx = append(idx, e)
		default:
			if path, err := cachedir.File(root, e.File); err == nil {
				_ = os.Remove(path)
			}
		}
	}
	return cachedir.Write(root, index, idx)
}
