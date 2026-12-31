package covcache

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"slices"

	"github.com/s0enke/todd/internal/lang"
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
	if idx, ok := Read[[]entry](root, index); ok {
		return idx
	}
	return []entry{{File: legacy}}
}

// Load reads the latest map of the project at root; ok is false if there
// is none or it cannot be read.
func Load(root string) (c Cache, ok bool) {
	return Read[Cache](root, entries(root)[0].File)
}

// Nearest reads the kept map whose tree differs from now in the fewest
// files, the newest of those (#763). Each map is of its own tree, so any
// is sound; the nearest has the fewest units to run again.
func Nearest(root string, now Tree) (c Cache, ok bool) {
	best := slices.MinFunc(entries(root), func(a, b entry) int {
		return cmp.Compare(Differing(a.Files, now.Files), Differing(b.Files, now.Files))
	})
	return Read[Cache](root, best.File)
}

// OrderOf is the hash of the imports and the order of initialization of each
// package that the kept map of now has (#2233): none if no kept map is of the
// files and the environment of now.
func OrderOf(root string, now Tree) (edges map[string]string, orders map[string][]string) {
	c, _ := Nearest(root, now) // no map is of no environment
	if c.Tree.Environment != now.Environment || Differing(c.Tree.Files, now.Files) > 0 {
		return nil, nil
	}
	return c.Edges, c.Orders
}

// BindingsOf are the bindings that a kept map has for the tree now (#2234):
// nil if no kept map is of its files and its environment, or if that map has
// none.
func BindingsOf(root string, now Tree) lang.Bindings {
	for _, e := range entries(root) {
		if Differing(e.Files, now.Files) > 0 {
			continue // its map is not read
		}
		if c, _ := Read[Cache](root, e.File); c.Tree.Environment == now.Environment {
			return c.Tree.Bindings
		}
	}
	return nil
}

// Differing counts the paths whose hash differs between a and b, or that
// one of them lacks.
func Differing(a, b map[string]string) (n int) {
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
func Save(root string, c Cache) error {
	return saveIn(root, index, "map-", c)
}

// SaveProven writes c as the newest proven map of the project at root: a
// map whose every result is verified for its own tree (#1767, Q140). They
// are kept as Save keeps its maps, but apart from them: a kept map may
// hold results of another tree, so none is ever a proven one.
func SaveProven(root string, c Cache) error {
	return saveIn(root, "proven-maps.json", "proven-", c)
}

// Proven reads the proven maps of the project at root, newest first,
// without those it cannot read (#1768).
func Proven(root string) (proven []Cache) {
	idx, _ := Read[[]entry](root, "proven-maps.json")
	for _, e := range idx {
		if c, ok := Read[Cache](root, e.File); ok {
			proven = append(proven, c)
		}
	}
	return proven
}

// saveIn is Save to the maps that the file index lists, each in a file
// named prefix and the hash of its tree.
func saveIn(root, index, prefix string, c Cache) error {
	b, _ := json.Marshal(c.Tree.Files) // sorted keys: one name per tree
	sum := sha256.Sum256(b)
	name := prefix + hex.EncodeToString(sum[:]) + ".json"
	if err := Write(root, name, c); err != nil {
		return err
	}
	idx := []entry{{File: name, Files: c.Tree.Files}}
	was, _ := Read[[]entry](root, index) // older versions' map stays out: Nearest no longer reads it
	for _, e := range was {
		switch {
		case e.File == name:
		case len(idx) < keptMaps:
			idx = append(idx, e)
		default:
			if path, err := file(root, e.File); err == nil {
				_ = os.Remove(path)
			}
		}
	}
	return Write(root, index, idx)
}
