package golang

import (
	"maps"
	"path/filepath"
	"slices"
)

// ParseTestPackages reads DepsCommand's stream: the dirs of the module's
// testing helpers (#629), relative to the module's. A package whose
// non-test files do not import testing, or a main package, is production,
// and so is all it builds against (go list's Deps are transitive); the
// rest is test code.
func (Go) ParseTestPackages(stdout []byte) ([]string, error) {
	all, err := listPackages(stdout)
	if err != nil {
		return nil, err
	}
	own := modulePackages(all)
	production := map[string]bool{}
	for name, p := range own {
		if p.Name == "main" || !slices.Contains(p.Imports, "testing") {
			production[name] = true
			for _, d := range p.Deps {
				production[d] = true
			}
		}
	}
	var dirs []string
	for _, name := range slices.Sorted(maps.Keys(own)) { // an import path orders as its dir
		if !production[name] {
			dir, _ := filepath.Rel(own[name].Module.Dir, own[name].Dir) // both absolute: cannot fail
			dirs = append(dirs, dir)
		}
	}
	return dirs, nil
}
