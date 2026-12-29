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
	var plain, forTest []string // a build for a test names only what no plain package has
	for _, name := range slices.Sorted(maps.Keys(all)) {
		if all[name].ForTest == "" {
			plain = append(plain, name)
		} else {
			forTest = append(forTest, name)
		}
	}
	packages := map[string]string{} // absolute path of a file -> its package
	for _, of := range []func(listedPackage) []string{compiledFiles, embeddedFiles} {
		for _, name := range slices.Concat(plain, forTest) {
			path, _, _ := strings.Cut(name, " [")
			for _, f := range of(all[name]) {
				f = filepath.Join(all[name].Dir, f)
				if _, ok := packages[f]; !ok {
					packages[f] = path
				}
			}
		}
	}
	var modules []string // of a workspace several; the project's is the outer one
	for _, p := range modulePackages(all) {
		modules = append(modules, p.Module.Dir)
	}
	out := map[string]string{}
	if len(modules) == 0 {
		return out, nil
	}
	root := slices.Min(modules)
	for _, f := range files {
		if name, ok := packages[filepath.Join(root, f)]; ok {
			out[f] = name
		}
	}
	return out, nil
}

// compiledFiles are the Go files of p that go build or go test compiles, with
// those that fail it because their header does not parse.
func compiledFiles(p listedPackage) []string {
	return slices.Concat(p.GoFiles, p.CgoFiles, p.TestGoFiles, p.XTestGoFiles, p.InvalidGoFiles)
}

// embeddedFiles are the files that p or a test of it embeds.
func embeddedFiles(p listedPackage) []string {
	return slices.Concat(p.EmbedFiles, p.TestEmbedFiles, p.XTestEmbedFiles)
}
