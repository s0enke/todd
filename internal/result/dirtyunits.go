package result

import (
	"path/filepath"

	"github.com/s0enke/todd/internal/lang"
)

// packageOf is the package m.Packages maps file's dir to, as EditedTestsFrom
// finds it, or "" for a dir m does not know (#1207).
func packageOf(m lang.CoverageMap, file string) string {
	var pkg string
	for p, dir := range m.Packages {
		if dir == filepath.ToSlash(filepath.Dir(file)) || dir == filepath.ToSlash(file) { // a PHP class maps to its file
			pkg = p
		}
	}
	return pkg
}
