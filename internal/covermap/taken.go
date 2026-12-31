// Package covermap holds the taken map, a coverage map and the tree it was
// taken of, and answers questions about it: which tests cover a line, and
// how far apart two trees are. Which of its units must run again is the
// question of package staleness.
package covermap

import (
	"crypto/sha256"
	"encoding/hex"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/savedby"
)

// Tree is what the map was built from, or the code of a check: every file's
// content hash and the shapes of the production source files, by path
// relative to the project root.
type Tree struct {
	Files  map[string]string
	Shapes map[string]lang.Shape
	Tests  map[string]TestFile
	Decls  map[string][]lang.Decl // a production file's declarations, if the adapter can split them (#720)
	// What the tree's tests run in, as outcomes.Run.Environment gives it:
	// the toolchain (#967), the exec prefix and the env (#1786); empty
	// without one, and on a map from before #1786.
	Environment string
	// Children: the tree's map says what child processes ran (lang.Block's
	// Child, #1740); false on a map from before it.
	Children bool
	// Bindings are the names that each declaration takes from other packages
	// (#2231); nil for an adapter that gives none, and on a map from before
	// #2231. A file without an entry is one whose bindings are not known.
	Bindings lang.Bindings
}

// Holds says whether t has file (slash-separated) with this content
// (#1331).
func (t Tree) Holds(file string, content []byte) bool {
	return t.Files[file] == FileHash(content)
}

// TestFile is a test file as its tests and the rest see it (#227).
type TestFile struct {
	NonTests string            // everything but the tests, as the adapter prints it
	Tests    map[string]string // each test's source by name
	Names    []string          // the classes it names, as lang.Shape's (#286)
	Decls    []lang.Decl       // NonTests split, if the adapter can (Q90)
}

// Taken is a taken map: a coverage map and the tree it was taken of.
type Taken struct {
	// SavedBy is for the metrics (#2084): the nearest maps of a store say
	// whose they are. No store writes it: it is as the asking clone sees it.
	SavedBy savedby.Clone `json:"-"`

	Tree Tree
	Map  lang.CoverageMap
	Deps map[string][]string // the adapter's ParseDeps of Tree (Q66); none on a kept map from before #2229
	// TestPackages: a lang.TestPackager's ParseTestPackages of Tree (#629).
	TestPackages []string
	// Missing are the data sets the run of a proven map had no result for
	// (#2060): a check that uses the map runs their whole tables.
	Missing []lang.UnitID `json:",omitempty"`
	// Edges is, for each package with tests, a hash of the imports between
	// the packages that its tests link in Tree (#2233); none on a map from
	// before it, or of a language without an order of initialization.
	Edges map[string]string `json:",omitempty"`
	// Orders is the order of initialization of the tests of a package, for
	// each package that todd asked for it (#2233, Reordered).
	Orders map[string][]string `json:",omitempty"`
}

// FileHash is a file's hash in Tree.Files, from its content (a symlink's:
// "symlink " and its target).
func FileHash(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// PackageOf is the package that is file (a PHP test class, #286) or whose
// dir (in pkgs: package -> dir) holds file, or the nearest dir above it.
func PackageOf(pkgs map[string]string, file string) (string, bool) {
	byDir := map[string]string{}
	for pkg, dir := range pkgs {
		byDir[dir] = pkg
	}
	for dir := file; ; dir = path.Dir(dir) {
		if pkg, ok := byDir[dir]; ok {
			return pkg, true
		}
		if dir == "." {
			return "", false
		}
	}
}

// Merge is old with the units of rerun in place of those of the same name,
// and in place of all units of the packages re-run whole. The embedded
// files and the packages that embed are rerun's: a re-run lists those of
// every package (#863).
func Merge(old, rerun lang.CoverageMap, whole ...string) lang.CoverageMap {
	fresh := map[lang.UnitID]bool{}
	for _, u := range rerun.Units {
		fresh[lang.UnitID{u.Package, u.Test}] = true
	}
	m := lang.CoverageMap{Unseen: rerun.Unseen, Embedding: rerun.Embedding, Packages: map[string]string{}}
	for _, u := range old.Units {
		if !fresh[lang.UnitID{u.Package, u.Test}] && !slices.Contains(whole, u.Package) {
			m.Units = append(m.Units, u)
			m.Packages[u.Package] = old.Packages[u.Package] // a package with units stays (#821)
		}
	}
	maps.Copy(m.Packages, rerun.Packages)
	m.Units = append(m.Units, rerun.Units...)
	return m
}

// Forget is m without the units asked to re-run, each test's data sets
// with it (#156): the re-run returns those of now, so a data set renamed
// or a test turned into a table leaves no old unit behind (#227).
func Forget(m lang.CoverageMap, asked []lang.Unit) lang.CoverageMap {
	out := m
	out.Units = slices.DeleteFunc(slices.Clone(m.Units), func(u lang.Unit) bool {
		return slices.ContainsFunc(asked, func(a lang.Unit) bool {
			return a.Package == u.Package && (a.Test == u.Test || strings.HasPrefix(u.Test, a.Test+"/"))
		})
	})
	return out
}
