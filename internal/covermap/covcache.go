// Package covcache keeps the coverage map between checks and says which of
// its units must run again after the code changed (#145).
package covermap

import (
	"crypto/sha256"
	"encoding/hex"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/s0enke/todd/internal/lang"
)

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

// Tree is what the map was built from, or the code of a check: every file's
// content hash and the shapes of the production source files, by path
// relative to the project root.
type Tree struct {
	Files  map[string]string
	Shapes map[string]lang.Shape
	Tests  map[string]TestFile
	Decls  map[string][]lang.Decl // a production file's declarations, if the adapter can split them (#720)
	// Toolchain fingerprints the toolchain that runs the tree's tests
	// (#967); empty without one.
	Toolchain string
}

// Cache is a coverage map and the tree it was built from.
type Cache struct {
	Tree Tree
	Map  lang.CoverageMap
	Deps map[string][]string // the adapter's ParseDeps of Tree, in the HEAD slot (Q66)
	// TestPackages: a lang.TestPackager's ParseTestPackages of Tree (#629).
	TestPackages []string
}

// TestFile is a test file as its tests and the rest see it (#227).
type TestFile struct {
	NonTests string            // everything but the tests, as the adapter prints it
	Tests    map[string]string // each test's source by name
	Names    []string          // the classes it names, as lang.Shape's (#286)
	Decls    []lang.Decl       // NonTests split, if the adapter can (Q90)
}

// FileHash is a file's hash in Tree.Files, from its content (a symlink's:
// "symlink " and its target).
func FileHash(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// Merge is old with the units of rerun in place of those of the same name,
// and in place of all units of the packages re-run whole. The embedded
// files are rerun's: a re-run lists those of every package (#863).
func Merge(old, rerun lang.CoverageMap, whole ...string) lang.CoverageMap {
	fresh := map[lang.UnitID]bool{}
	for _, u := range rerun.Units {
		fresh[lang.UnitID{u.Package, u.Test}] = true
	}
	m := lang.CoverageMap{Unseen: rerun.Unseen, Packages: map[string]string{}}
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
