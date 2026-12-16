package golang

import (
	"path/filepath"
	"slices"
	"strings"
)

// BuiltFiles are the files the listed packages in the module's tree
// compile, relative to the module's dir (#1389): their GoFiles and
// CgoFiles. Files no build compiles (testdata, build-ignored ones, other
// GOOS ones) are not.
func (Go) BuiltFiles(stdout []byte) (map[string]bool, error) {
	all, err := listPackages(stdout)
	if err != nil {
		return nil, err
	}
	root := ""
	for _, p := range modulePackages(all) {
		root = p.Module.Dir
	}
	out := map[string]bool{}
	for _, p := range all {
		// the module of a standard, cached or vendored package (no Dir) is
		// not in the tree
		if mod, _ := filepath.Rel(root, p.Module.Dir); !filepath.IsLocal(mod) {
			continue
		}
		// p.test is the test main, its _testmain.go no file on disk
		if rel, _ := filepath.Rel(root, p.Dir); p.ForTest == "" && !strings.HasSuffix(p.ImportPath, ".test") {
			for _, f := range slices.Concat(p.GoFiles, p.CgoFiles) {
				out[filepath.Join(rel, f)] = true
			}
		}
	}
	return out, nil
}
