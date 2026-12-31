package cached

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
// so Nearest picks one without reading every map.
const index = "maps.json"

// legacy is the one map older versions kept: without an index, it is the
// only one.
const legacy = "coverage-map.json"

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

// saveIn is Save to the maps that the file index lists, each in a file
// named prefix and the hash of its tree.
func saveIn(root, index, prefix string, c covermap.Taken) error {
	b, _ := json.Marshal(c.Tree.Files) // sorted keys: one name per tree
	sum := sha256.Sum256(b)
	name := prefix + hex.EncodeToString(sum[:]) + ".json"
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
			if path, err := cachedir.Path(root, e.File); err == nil {
				_ = os.Remove(path)
			}
		}
	}
	return cachedir.Write(root, index, idx)
}

// Files is the store of the coverage maps in the project's cache dir.
type Files struct{}

// Nearest may take any kept map, because a map holds its own tree to compare
// with. The fewest differing files is an estimate for the fewest units to run
// again.
func (Files) Nearest(root string, now covermap.Tree) (covermap.Taken, bool) {
	best := slices.MinFunc(entries(root), func(a, b entry) int {
		return cmp.Compare(covermap.Differing(a.Files, now.Files), covermap.Differing(b.Files, now.Files))
	})
	return cachedir.Read[covermap.Taken](root, best.File)
}

// Proven leaves out the maps that it cannot read (#1768).
func (Files) Proven(root string) (proven []covermap.Taken) {
	idx, _ := cachedir.Read[[]entry](root, "proven-maps.json")
	for _, e := range idx {
		if c, ok := cachedir.Read[covermap.Taken](root, e.File); ok {
			proven = append(proven, c)
		}
	}
	return proven
}

// Save keeps the maps of the trees before c up to keptMaps and removes the
// oldest. Two checks saving at once: the last index wins and may drop the
// other's map, which only costs a map run.
func (Files) Save(root string, c covermap.Taken) error { return saveIn(root, index, "map-", c) }

func (Files) Latest(root string) (covermap.Taken, bool) {
	return cachedir.Read[covermap.Taken](root, entries(root)[0].File)
}

// Of reads no map of another tree (#2234): the index has the files of each.
func (Files) Of(root string, now covermap.Tree) (covermap.Taken, bool) {
	for _, e := range entries(root) {
		if covermap.Differing(e.Files, now.Files) > 0 {
			continue
		}
		if c, ok := cachedir.Read[covermap.Taken](root, e.File); ok && c.Tree.Environment == now.Environment {
			return c, true
		}
	}
	return covermap.Taken{}, false
}

// SaveProven keeps the proven maps (#1767, Q140) as Save keeps its maps, but
// apart from them: a kept map may hold results of another tree, so none is
// ever a proven one.
func (Files) SaveProven(root string, c covermap.Taken) error {
	return saveIn(root, "proven-maps.json", "proven-", c)
}

func (Files) Head(root string) (covermap.Taken, bool) {
	return cachedir.Read[covermap.Taken](root, "head-map.json")
}

func (Files) SaveHead(root string, c covermap.Taken) error {
	return cachedir.Write(root, "head-map.json", c)
}

// lastGreen is the map beside the record of the last green. It has its own
// file: it is too big to read on every check that only needs the record.
const lastGreen = "last-green-map.json"

func (Files) LastGreen(root string) (covermap.Taken, bool) {
	return cachedir.Read[covermap.Taken](root, lastGreen)
}

func (Files) SaveLastGreen(root string, c covermap.Taken) error {
	return cachedir.Write(root, lastGreen, c)
}

func (Files) DropLastGreen(root string) { cachedir.Remove(root, lastGreen) }
