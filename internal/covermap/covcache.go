// Package covcache keeps the coverage map between checks and says which of
// its units must run again after the code changed (#145).
package covermap

import (
	"crypto/sha256"
	"encoding/hex"
	"path"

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
