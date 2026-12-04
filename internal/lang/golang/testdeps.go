package golang

import "path/filepath"

// TestDeps reads go list's JSON stream: the packages the tests of the
// package in dir link, as ParseDeps lists them (#985). The package is the
// module's one whose dir, relative to the module's, is dir.
func (g Go) TestDeps(stdout []byte, dir string) (map[string]bool, error) {
	all, err := listPackages(stdout)
	if err != nil {
		return nil, err
	}
	deps, _ := g.ParseDeps(stdout) // the stream listPackages read
	out := map[string]bool{}
	for name, p := range modulePackages(all) {
		if rel, _ := filepath.Rel(p.Module.Dir, p.Dir); rel == dir {
			for _, d := range deps[name] {
				out[d] = true
			}
		}
	}
	return out, nil
}
