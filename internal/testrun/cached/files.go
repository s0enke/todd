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
	"github.com/s0enke/todd/internal/savedby"
)

// keptMaps is how many trees' maps a clone keeps (#763): after a denied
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

// entry is a kept map: its file in the cache dir, the files of the tree, the
// absolute path of the clone that saved it, "" from an older version, and the
// environment of the tree.
type entry struct {
	File        string
	Files       map[string]string
	Clone       string
	Environment string
}

// by says whether clone saved e. An older version named no clone, but each had
// its own index.
func (e entry) by(clone string) bool { return e.Clone == "" || e.Clone == clone }

// read is the map of e in dir, with whose it is for clone (#2084).
func (e entry) read(dir, clone string) (covermap.Taken, bool) {
	c, ok := cachedir.Read[covermap.Taken](dir, e.File)
	c.SavedBy = savedby.Of(e.Clone, clone)
	return c, ok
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

// saveIn is Save to the maps in dir that the file index lists, each in a file
// named prefix and the hash of its tree and, if the clones share dir, of the
// clone at root. It returns the name of that file.
func saveIn(dir, root, index, prefix string, c covermap.Taken) (string, error) {
	clone, err := filepath.Abs(root)
	if err != nil {
		return "", err // no working dir: each clone would take the map for its own
	}
	b, _ := json.Marshal(c.Tree.Files) // sorted keys: one name per tree
	if dir != root {
		b = append(b, clone...)
	}
	sum := sha256.Sum256(b)
	name := prefix + hex.EncodeToString(sum[:]) + ".json"
	if err := cachedir.Write(dir, name, c); err != nil {
		return "", err
	}
	idx := []entry{{File: name, Files: c.Tree.Files, Clone: clone, Environment: c.Tree.Environment}}
	was, _ := cachedir.Read[[]entry](dir, index) // older versions' map stays out: Nearest no longer reads it
	own := 1
	for _, e := range was {
		if e.File == name {
			continue
		}
		_, err := os.Stat(e.Clone)
		// A gone clone, such as a checkpoint's copy, saves no more. A map
		// saved days ago may be of a clone that is out of use (#2082).
		keep := !errors.Is(err, os.ErrNotExist) && !expired(dir, e.File)
		if e.by(clone) {
			own++
			keep = own <= keptMaps
		}
		if keep {
			idx = append(idx, e)
		} else {
			cachedir.Remove(dir, e.File)
		}
	}
	return name, cachedir.Write(dir, index, idx)
}

// Files is the store of the coverage maps in the project's cache dir. Checks
// can use it at once: a lock guards each index together with its maps. The
// clones of Project share the kept and the proven maps (#2081); with "" each
// root has its own.
type Files struct{ Project string }

// shared is the root whose cache dir has the maps that the clone at root
// shares: for a project a name that no folder can have.
func (f Files) shared(root string) string {
	if f.Project == "" {
		return root
	}
	return "/\x00" + f.Project
}

// Nearest may take any kept map, because a map holds its own tree to compare
// with. The fewest differing files is an estimate for the fewest units to run
// again.
func (f Files) Nearest(root string, now covermap.Tree) (c covermap.Taken, ok bool) {
	dir := f.shared(root)
	clone, _ := filepath.Abs(root) // Path finds it too
	reading(dir, func() {
		idx := usable(entries(dir), clone, now)
		if len(idx) == 0 {
			return
		}
		c, ok = slices.MinFunc(idx, nearer(now)).read(dir, clone)
	})
	return c, ok
}

// Proven leaves out the maps that it cannot read (#1768).
func (f Files) Proven(root string) (proven []covermap.Taken) {
	dir := f.shared(root)
	reading(dir, func() {
		idx, _ := cachedir.Read[[]entry](dir, "proven-maps.json")
		for _, e := range idx {
			if c, ok := cachedir.Read[covermap.Taken](dir, e.File); ok {
				proven = append(proven, c)
			}
		}
	})
	return proven
}

// readProven is how many proven maps NearestProven reads: a refresh that reads
// three takes seconds (#2081).
const readProven = 3

// NearestProven picks the maps by the file hashes of the index, as Nearest
// does, and leaves out those that it cannot read (#1768).
func (f Files) NearestProven(root string, now covermap.Tree) (proven []covermap.Taken) {
	dir := f.shared(root)
	clone, _ := filepath.Abs(root) // Path finds it too
	reading(dir, func() {
		idx, _ := cachedir.Read[[]entry](dir, "proven-maps.json")
		// An own map of another environment leaves every unit stale: it takes no
		// place of one that can answer. An older version noted none.
		idx = slices.DeleteFunc(usable(idx, clone, now), func(e entry) bool {
			return e.Environment != "" && e.Environment != now.Environment
		})
		near := slices.Clone(idx)
		slices.SortStableFunc(near, nearer(now))
		near = near[:min(readProven, len(near))]
		for _, e := range idx { // newest first
			if !slices.ContainsFunc(near, func(n entry) bool { return n.File == e.File }) {
				continue
			}
			if c, ok := e.read(dir, clone); ok {
				proven = append(proven, c)
			}
		}
	})
	return proven
}

// usable are the entries of idx whose maps can answer for now in clone. A map
// that another clone made in another environment leaves every unit stale.
func usable(idx []entry, clone string, now covermap.Tree) []entry {
	return slices.DeleteFunc(idx, func(e entry) bool {
		return !e.by(clone) && e.Environment != now.Environment
	})
}

// nearer compares two entries by how many files of their trees differ from now.
func nearer(now covermap.Tree) func(a, b entry) int {
	return func(a, b entry) int {
		return cmp.Compare(covermap.Differing(a.Files, now.Files), covermap.Differing(b.Files, now.Files))
	}
}

// Save keeps the maps of the clone's trees before c up to keptMaps and removes
// its oldest. The maps of another clone stay until its folder is gone or they
// are expired.
func (f Files) Save(root string, c covermap.Taken) error {
	dir := f.shared(root)
	return saving(dir, func() error {
		name, err := saveIn(dir, root, index, "map-", c)
		if err != nil {
			return err
		}
		return cachedir.Write(root, latest, name)
	})
}

// Latest is the clone's own: its cache dir names the file. The name from an
// older version's index is of a file that no shared dir has.
func (f Files) Latest(root string) (c covermap.Taken, ok bool) {
	dir := f.shared(root)
	reading(dir, func() {
		name, named := cachedir.Read[string](root, latest)
		if !named {
			name = entries(root)[0].File
		}
		c, ok = cachedir.Read[covermap.Taken](dir, name)
	})
	return c, ok
}

// Of reads no map of another tree (#2234): the index has the files of each.
func (f Files) Of(root string, now covermap.Tree) (of covermap.Taken, found bool) {
	dir := f.shared(root)
	reading(dir, func() {
		for _, e := range entries(dir) {
			if covermap.Differing(e.Files, now.Files) > 0 {
				continue
			}
			if c, ok := cachedir.Read[covermap.Taken](dir, e.File); ok && c.Tree.Environment == now.Environment {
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
func (f Files) SaveProven(root string, c covermap.Taken) error {
	dir := f.shared(root)
	return saving(dir, func() error {
		_, err := saveIn(dir, root, "proven-maps.json", "proven-", c)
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
