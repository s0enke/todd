package golang

import (
	"maps"
	"path/filepath"
	"slices"
	"strings"
)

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
// packages there too, the standard library and the module cache not. A test
// may run a copy of a .go file one of them embeds, so the package compiling
// that file and all it links count too (#1913). Nil, unknown, if no listed
// package's own build compiles it, if go list reports an error of the
// package, its tests or another of these packages, in the tree or not, if
// it lists one of them only as its build for a test, or if a build of one in
// the tree may take in what the listing does not tell (buildsUnlisted).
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
	for _, p := range all { // an error of its tests is on an entry of their build
		if rel, _ := filepath.Rel(root, p.Dir); rel == dir && p.Error != nil {
			return nil, nil
		}
	}
	compiling := compilingPackages(all)
	out := map[string]bool{}
	for grew := true; grew; { // an embedded file's packages may embed further ones
		n := len(deps)
		for _, name := range slices.Collect(maps.Keys(deps)) {
			p, listed := all[name]
			if !listed { // only its build for a test is, or no package compiles the file
				return nil, nil
			}
			if p.Error != nil { // the listing may lack what it embeds or links
				return nil, nil
			}
			rel, _ := filepath.Rel(root, p.Dir)
			if !filepath.IsLocal(rel) {
				continue
			}
			if buildsUnlisted(p, rel == dir) {
				return nil, nil
			}
			out[rel] = true
			for _, f := range embeddedGoFiles(p, rel == dir) {
				by := compiling[f] // "" if none does: no package's name
				for _, d := range append([]string{by}, all[by].Deps...) {
					deps[d] = true
				}
			}
		}
		grew = len(deps) > n
	}
	return out, nil
}

// buildsUnlisted says whether a build of p may take in what go list does not
// tell (#1391): a C, assembly or SWIG file can include any file, and one a
// build condition leaves out of the listing may be in the mutation wrapper's
// build, which has cgo off (mutagoRun), and link further packages. With
// tests, a test file left out counts too.
func buildsUnlisted(p listedPackage, tests bool) bool {
	return len(p.CgoFiles)+len(p.SFiles)+len(p.SwigFiles)+len(p.SwigCXXFiles)+len(p.IgnoredOtherFiles) > 0 ||
		slices.ContainsFunc(p.IgnoredGoFiles, func(f string) bool { return tests || !strings.HasSuffix(f, "_test.go") })
}

// compilingPackages are the paths of the files the listed packages' own
// builds compile, each with its package.
func compilingPackages(all map[string]listedPackage) map[string]string {
	out := map[string]string{}
	for name, p := range all {
		if p.ForTest != "" { // a test build
			continue
		}
		for _, f := range slices.Concat(p.GoFiles, p.CgoFiles) {
			out[filepath.Join(p.Dir, f)] = name
		}
	}
	return out
}

// embeddedGoFiles are the paths of the .go files p embeds, with tests its
// tests' too.
func embeddedGoFiles(p listedPackage, tests bool) []string {
	files := p.EmbedFiles
	if tests {
		files = slices.Concat(files, p.TestEmbedFiles, p.XTestEmbedFiles)
	}
	var out []string
	for _, f := range files {
		if filepath.Ext(f) == ".go" {
			out = append(out, filepath.Join(p.Dir, f))
		}
	}
	return out
}
