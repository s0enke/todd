// Package covcache keeps the coverage map between checks and says which of
// its units must run again after the code changed (#145).
package covcache

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"

	"github.com/s0enke/todd/internal/lang"
)

// Tree is what the map was built from, or the code of a check: every file's
// content hash and the shapes of the production source files, by path
// relative to the project root.
type Tree struct {
	Files  map[string]string
	Shapes map[string]lang.Shape
}

// Cache is a coverage map and the tree it was built from.
type Cache struct {
	Tree Tree
	Map  lang.CoverageMap
}

// Shaper is the part of a language adapter Scan needs.
type Shaper interface {
	Classify(path string) lang.Kind
	Shape(src []byte) (lang.Shape, error)
}

// Scan reads the tree under root: every file, and the shape of each
// production file.
func Scan(root string, l Shaper) (Tree, error) {
	t := Tree{Files: map[string]string{}, Shapes: map[string]lang.Shape{}}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if d.Type()&fs.ModeSymlink != 0 { // by its target: it may be a directory
			target, err := os.Readlink(path)
			sum := sha256.Sum256([]byte("symlink " + target))
			t.Files[rel] = hex.EncodeToString(sum[:])
			return err
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(b)
		t.Files[rel] = hex.EncodeToString(sum[:])
		if l.Classify(rel) == lang.Production {
			t.Shapes[rel], err = l.Shape(b)
		}
		return err
	})
	return t, err
}

// file is where the cache of the project at root lives: in the user's cache
// dir (like Go's build cache), never in the project.
func file(root string) (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(root))
	return filepath.Join(dir, "todd", hex.EncodeToString(sum[:]), "coverage-map.json"), nil
}

// Load reads the cache of the project at root; ok is false if there is none
// or it cannot be read.
func Load(root string) (c Cache, ok bool) {
	path, err := file(root)
	if err != nil {
		return Cache{}, false
	}
	b, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(b, &c) != nil {
		return Cache{}, false
	}
	return c, true
}

// Save writes c as the cache of the project at root. It renames a complete
// temp file into place, so a check running at the same time never reads
// half a cache.
func Save(root string, c Cache) error {
	path, err := file(root)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.Marshal(c)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), "coverage-map-*.json")
	if err != nil {
		return err
	}
	_, err = tmp.Write(b)
	if err := errors.Join(err, tmp.Close()); err != nil {
		_ = os.Remove(tmp.Name())
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// Stale says which units of c must run again for the code in now, or all:
// rebuild the whole map. A changed function body re-runs the units that ran
// it. A test or other file changed, added or removed re-runs its package
// whole (a unit with Test ""): the package of its dir, or of the nearest dir
// above. Any other change (a production file added or removed or changed
// outside function bodies, a function added, removed or renamed, a file in
// no package) rebuilds the map.
func Stale(c Cache, now Tree) (stale []lang.Unit, all bool) {
	paths := map[string]bool{}
	for p := range now.Files {
		paths[p] = true
	}
	for p := range c.Tree.Files {
		paths[p] = true
	}
	whole := map[string]bool{}
	var changed []lang.Block // the changed bodies, in the cached tree's lines
	for _, path := range slices.Sorted(maps.Keys(paths)) {
		old, inOld := c.Tree.Files[path]
		h, inNow := now.Files[path]
		if inOld && inNow && old == h {
			continue
		}
		was, ok := c.Tree.Shapes[path]
		is, ok2 := now.Shapes[path]
		if !ok && !ok2 {
			pkg, found := packageOf(c.Map.Packages, path)
			if !found {
				return nil, true
			}
			whole[pkg] = true
			continue
		}
		if !ok || !ok2 || was.Skeleton != is.Skeleton || len(was.Funcs) != len(is.Funcs) {
			return nil, true
		}
		for k, f := range was.Funcs {
			g, ok := is.Funcs[k]
			if !ok {
				return nil, true
			}
			if g.Body != f.Body {
				changed = append(changed, lang.Block{File: path, From: f.From, To: f.To})
			}
		}
	}
	for _, u := range c.Map.Units {
		if !whole[u.Package] && ranAny(u.Ran, changed) {
			stale = append(stale, u)
		}
	}
	for _, pkg := range slices.Sorted(maps.Keys(whole)) {
		stale = append(stale, lang.Unit{Package: pkg})
	}
	return stale, false
}

// packageOf is the package whose dir (in pkgs: package -> dir) holds file,
// or the nearest dir above it.
func packageOf(pkgs map[string]string, file string) (string, bool) {
	byDir := map[string]string{}
	for pkg, dir := range pkgs {
		byDir[dir] = pkg
	}
	for dir := path.Dir(file); ; dir = path.Dir(dir) {
		if pkg, ok := byDir[dir]; ok {
			return pkg, true
		}
		if dir == "." {
			return "", false
		}
	}
}

// ranAny says whether a block of ran lies in one of funcs.
func ranAny(ran, funcs []lang.Block) bool {
	for _, b := range ran {
		for _, f := range funcs {
			if b.File == f.File && f.From <= b.From && b.To <= f.To {
				return true
			}
		}
	}
	return false
}

// Merge is old with the units of rerun in place of those of the same name,
// and in place of all units of the packages re-run whole.
func Merge(old, rerun lang.CoverageMap, whole ...string) lang.CoverageMap {
	fresh := map[[2]string]bool{}
	for _, u := range rerun.Units {
		fresh[[2]string{u.Package, u.Test}] = true
	}
	m := lang.CoverageMap{Embedded: old.Embedded}
	for _, u := range old.Units {
		if !fresh[[2]string{u.Package, u.Test}] && !slices.Contains(whole, u.Package) {
			m.Units = append(m.Units, u)
		}
	}
	m.Units = append(m.Units, rerun.Units...)
	return m
}
