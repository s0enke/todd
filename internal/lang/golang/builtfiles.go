package golang

import (
	"maps"
	"path/filepath"
	"slices"
	"strings"
)

// BuiltFiles are the files the listed packages in the module's tree
// compile, relative to the module's dir (#1389): their GoFiles and
// CgoFiles. Files no build compiles (testdata, build-ignored ones, other
// GOOS ones) are not, nor are files a listed package or its tests embed: a
// test may run a copy of one without linking it (#1913).
func (Go) BuiltFiles(stdout []byte) (map[string]bool, error) {
	embedded, _ := listedFiles(stdout, func(p listedPackage) []string { // the same list: its error is built's
		return slices.Concat(p.EmbedFiles, p.TestEmbedFiles, p.XTestEmbedFiles)
	})
	built, err := listedFiles(stdout, func(p listedPackage) []string { return slices.Concat(p.GoFiles, p.CgoFiles) })
	maps.DeleteFunc(built, func(f string, _ bool) bool { return embedded[f] })
	return built, err
}

// BuiltTestFiles are the test files the listed packages in the module's
// tree compile into their tests, relative to the module's dir (#1410):
// their TestGoFiles and XTestGoFiles. A test file a build constraint
// excludes is in IgnoredGoFiles, so not. One whose header doesn't parse
// (InvalidGoFiles) fails the test build, so it counts.
func (Go) BuiltTestFiles(stdout []byte) (map[string]bool, error) {
	return listedFiles(stdout, func(p listedPackage) []string {
		return slices.Concat(p.TestGoFiles, p.XTestGoFiles, p.InvalidGoFiles)
	})
}

// listedFiles are files of the listed packages in the module's tree,
// relative to the module's dir.
func listedFiles(stdout []byte, files func(listedPackage) []string) (map[string]bool, error) {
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
			for _, f := range files(p) {
				out[filepath.Join(rel, f)] = true
			}
		}
	}
	return out, nil
}
