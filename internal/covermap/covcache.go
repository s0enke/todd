// Package covcache keeps the coverage map between checks and says which of
// its units must run again after the code changed (#145).
package covermap

import (
	"path"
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
