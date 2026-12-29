package golang

import (
	"maps"
	"path/filepath"
	"slices"
	"strings"
)

// PackagesOf reads DepsCommand's stdout: each of files, relative to the
// project root, that the project's tests can run -> the import path of its
// package. A file they cannot run is absent (#2201). A package that compiles
// a file names it, also if the file does not parse. Else the first package,
// in sorted order, that embeds it does: a test can write a copy of the file
// and run it. The dir of a package counts and not that of its module, as a
// vendored package has none.
func (Go) PackagesOf(stdout []byte, files []string) (map[string]string, error) {
	all, err := listPackages(stdout)
	if err != nil {
		return nil, err
	}
	packages := map[string]string{} // absolute path of a file -> its package
	for _, of := range []func(listedPackage) []string{compiledFiles, embeddedFiles} {
		// sorted, "m" names its external tests before "m_test [m.test]" does
		for _, name := range slices.Sorted(maps.Keys(all)) {
			path, _, _ := strings.Cut(name, " [")
			for _, f := range of(all[name]) {
				f = filepath.Join(all[name].Dir, f)
				if _, ok := packages[f]; !ok {
					packages[f] = path
				}
			}
		}
	}
	root := "" // of one module: ./... skips each dir below with a go.mod, also in a workspace
	for _, p := range modulePackages(all) {
		root = max(root, p.Module.Dir) // a package with a bad import path has no module
	}
	out := map[string]string{}
	for _, f := range files {
		if name, ok := packages[filepath.Join(root, f)]; ok {
			out[f] = name
		}
	}
	return out, nil
}

// compiledFiles are the Go files of p that go build or go test compiles, with
// those that fail it because their header does not parse. Only the tests of a
// matched package run, so the test files of another one do not count.
func compiledFiles(p listedPackage) []string {
	files := slices.Concat(p.GoFiles, p.CgoFiles, p.InvalidGoFiles)
	if len(p.Match) > 0 {
		files = slices.Concat(files, p.TestGoFiles, p.XTestGoFiles)
	}
	return files
}

// embeddedFiles are the files that p embeds, and those that its tests embed
// if they run.
func embeddedFiles(p listedPackage) []string {
	files := p.EmbedFiles
	if len(p.Match) > 0 {
		files = slices.Concat(files, p.TestEmbedFiles, p.XTestEmbedFiles)
	}
	return files
}
