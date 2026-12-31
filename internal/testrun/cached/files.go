package cached

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"

	"github.com/rogpeppe/go-internal/lockedfile"

	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/covermap"
)

// keptMaps is how many trees' maps a project keeps (#763): after a denied
// edit, the map of the tree before it is still there.
const keptMaps = 3

// index lists the kept maps, newest first, with their trees' file hashes,
// so Nearest picks one without reading every map.
const index = "maps.json"

// latest names the file of the map saved last (#2080). Older versions wrote
// none: there it is the first entry of the index.
const latest = "latest-map.json"

// legacy is the one map older versions kept: without an index, it is the
// only one.
const legacy = "coverage-map.json"

// entry is a kept map: its file in the cache dir, its tree's files and the
// absolute path of the clone that saved it, "" from an older version.
type entry struct {
	File  string
	Files map[string]string
	Clone string
}

// locked runs do with the lock of the indexes and their maps (#2080): with the
// flag os.O_RDONLY beside other readers, with os.O_RDWR alone. Without the lock
// do does not run.
func locked(path string, flag int, do func() error) error {
	lock, err := lockedfile.OpenFile(path, flag|os.O_CREATE, 0o644)
	if err != nil {
		return err
	}
	return errors.Join(do(), lock.Close())
}

// reading runs do beside other readers. Without the lock the caller has no
// map, which costs a map run.
func reading(root string, do func()) {
	path, _ := cachedir.Path(root, "maps.lock") // no cache dir: "", which cannot be locked
	_ = locked(path, os.O_RDONLY, func() error { do(); return nil })
}

// saving runs do while no other check reads or saves.
func saving(root string, do func() error) error {
	path, _ := cachedir.Path(root, "maps.lock") // no cache dir: "", which cannot be locked
	_ = os.MkdirAll(filepath.Dir(path), 0o755)  // no dir: no lock
	return locked(path, os.O_RDWR, do)
}

// entries are the kept maps of the project at root, newest first.
func entries(root string) []entry {
	if idx, ok := cachedir.Read[[]entry](root, index); ok {
		return idx
	}
	return []entry{{File: legacy}}
}

// saveIn is Save to the maps that the file index lists, each in a file
// named prefix and the hash of its tree. It returns the name of that file.
func saveIn(root, index, prefix string, c covermap.Taken) (string, error) {
	b, _ := json.Marshal(c.Tree.Files) // sorted keys: one name per tree
	sum := sha256.Sum256(b)
	name := prefix + hex.EncodeToString(sum[:]) + ".json"
	if err := cachedir.Write(root, name, c); err != nil {
		return "", err
	}
	clone, _ := filepath.Abs(root) // Write has found it
	idx := []entry{{File: name, Files: c.Tree.Files, Clone: clone}}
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
	return name, cachedir.Write(root, index, idx)
}

// Files is the store of the coverage maps in the project's cache dir. Checks
// can use it at once: a lock guards each index together with its maps.
type Files struct{}

// Nearest may take any kept map, because a map holds its own tree to compare
// with. The fewest differing files is an estimate for the fewest units to run
// again.
func (Files) Nearest(root string, now covermap.Tree) (c covermap.Taken, ok bool) {
	reading(root, func() {
		best := slices.MinFunc(entries(root), func(a, b entry) int {
			return cmp.Compare(covermap.Differing(a.Files, now.Files), covermap.Differing(b.Files, now.Files))
		})
		c, ok = cachedir.Read[covermap.Taken](root, best.File)
	})
	return c, ok
}

// Proven leaves out the maps that it cannot read (#1768).
func (Files) Proven(root string) (proven []covermap.Taken) {
	reading(root, func() {
		idx, _ := cachedir.Read[[]entry](root, "proven-maps.json")
		for _, e := range idx {
			if c, ok := cachedir.Read[covermap.Taken](root, e.File); ok {
				proven = append(proven, c)
			}
		}
	})
	return proven
}

// Save keeps the maps of the trees before c up to keptMaps and removes the
// oldest.
func (Files) Save(root string, c covermap.Taken) error {
	return saving(root, func() error {
		name, err := saveIn(root, index, "map-", c)
		if err != nil {
			return err
		}
		return cachedir.Write(root, latest, name)
	})
}

func (Files) Latest(root string) (c covermap.Taken, ok bool) {
	reading(root, func() {
		name, named := cachedir.Read[string](root, latest)
		if !named {
			name = entries(root)[0].File
		}
		c, ok = cachedir.Read[covermap.Taken](root, name)
	})
	return c, ok
}

// Of reads no map of another tree (#2234): the index has the files of each.
func (Files) Of(root string, now covermap.Tree) (of covermap.Taken, found bool) {
	reading(root, func() {
		for _, e := range entries(root) {
			if covermap.Differing(e.Files, now.Files) > 0 {
				continue
			}
			if c, ok := cachedir.Read[covermap.Taken](root, e.File); ok && c.Tree.Environment == now.Environment {
				of, found = c, true
				return
			}
		}
	})
	return of, found
}

// SaveProven keeps the proven maps (#1767, Q140) as Save keeps its maps, but
// apart from them: a kept map may hold results of another tree, so none is
// ever a proven one.
func (Files) SaveProven(root string, c covermap.Taken) error {
	return saving(root, func() error {
		_, err := saveIn(root, "proven-maps.json", "proven-", c)
		return err
	})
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
