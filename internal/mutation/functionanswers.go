package mutation

import (
	"maps"
	"path/filepath"
	"slices"

	"github.com/s0enke/todd/internal/functionkey"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/outcomes"
	"github.com/s0enke/todd/internal/testrun"
)

// Calls are the facts of the function key (#2069), all from one listing of the
// tree of the run: by package dir and test, the functions that the test could
// call (lang.TestCaller), and what SelectionFacts' Reach and Built say, which
// are of the tree with the edit. The zero value says that nothing is known.
type Calls struct {
	Of    map[string]map[string]map[lang.Function]bool
	Reach map[string]map[string]bool
	Built map[string]bool
}

// productionBut is the view of a tree without l's test files and without the
// files that out names.
func productionBut(l lang.Language, out func(path string) bool) *testrun.View {
	return &testrun.View{Without: func(path string) bool { return l.Classify(path) == lang.Test || out(path) }}
}

// functionAnswers are the answers of package dir pkg under the function key
// (#2069): mutated are the files over the run's tree, production those of
// production, and oc the outcomes without the test files. why says what makes
// the key unknown for the whole package, "" for nothing.
func (s Selection) functionAnswers(oc *outcomes.Check, pkg string, mutated, production map[string]string) (a *answers, why string) {
	calls, known := s.f.Calls.Of[pkg]
	dirs, built := s.f.Calls.Reach[pkg], s.f.Calls.Built
	_, names := s.l.(lang.CatchNamer)
	switch {
	case !names: // its answers hold no tests, so no digests either
		return nil, "the adapter does not name the test that caught a mutant"
	case !known:
		return nil, "it is not known what the tests could call"
	case s.noMap != "": // the map is of another tree
		return nil, "no map: " + s.noMap
	}
	if why := s.beyond(pkg, dirs); why != "" {
		return nil, why
	}
	// The code of the tree that leaves its key. In a linked folder, the key of
	// a function and its answer hold what counts of it. Nothing depends on the
	// rest (leaves).
	code := func(path string) bool {
		return built[path] && !vendored(s.l, path) && s.l.Classify(path) == lang.Production
	}
	srcs := map[string]string{}
	for dir := range dirs {
		maps.Copy(srcs, sources(s.root, dir, mutated))
	}
	maps.DeleteFunc(srcs, func(path, _ string) bool { return !code(path) })
	p, why := functionkey.Of(s.l, pkg, srcs, calls)
	if why != "" {
		return nil, why
	}
	read := s.reads(pkg)
	out := func(path string) bool { return code(path) || leaves(s.l, built, dirs, path) && !read[path] }
	// The ids hold the test files of pkg, the key of the tree holds the rest.
	held := func(path string) bool {
		if s.l.Classify(path) == lang.Test {
			return filepath.Dir(path) == pkg
		}
		return !out(path)
	}
	runs := runsIn(s.cov, pkg, s.l)
	units := slices.DeleteFunc(slices.Clone(s.cov.Units), func(u lang.Unit) bool { return !runs(u.Package) })
	inKey := maps.Clone(production)
	maps.DeleteFunc(inKey, func(path, _ string) bool { return out(path) })
	return &answers{
		key: "functions", view: productionBut(s.l, out), oc: oc.Production(out), production: inKey, fresh: s.freshReads(pkg),
		of: func(f string, ids map[string]string) (under, string) {
			code, why := p.Key(f)
			if why != "" {
				return under{}, why
			}
			digests, why := p.Digests(slices.Sorted(maps.Keys(ids)), units, held)
			if why != "" {
				return under{}, why
			}
			tests := map[string]string{}
			for name, id := range ids {
				tests[name] = id + " " + digests[name]
			}
			return under{[]string{code}, tests, func(test string) bool { return p.Could(test, f) }}, ""
		},
	}, ""
}
