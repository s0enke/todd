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

// TestDepDirs are the dirs of TestDeps' packages in the module's tree,
// relative to the module's dir (#1389): nested modules and vendored
// packages there too, the standard library and the module cache not.
func (g Go) TestDepDirs(stdout []byte, dir string) (map[string]bool, error) {
	deps, err := g.TestDeps(stdout, dir)
	if err != nil {
		return nil, err
	}
	all, _ := listPackages(stdout) // the stream TestDeps read
	root := ""
	for _, p := range modulePackages(all) {
		root = p.Module.Dir
	}
	out := map[string]bool{}
	for name := range deps {
		if rel, _ := filepath.Rel(root, all[name].Dir); filepath.IsLocal(rel) {
			out[rel] = true
		}
	}
	return out, nil
}
