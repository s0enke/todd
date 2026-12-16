package mutation

import (
	"path/filepath"

	"github.com/s0enke/todd/internal/lang"
)

// runsIn says whether a mutation run of package dir pkg can run the tests
// of package p of cov: only its own, or with lang.CrossTester those its
// MutationRuns names (#477).
func runsIn(cov lang.CoverageMap, pkg string, l lang.Language) func(p string) bool {
	runs := func(p string) bool { return cov.Packages[p] == filepath.ToSlash(pkg) } // Go: only its own
	if x, ok := l.(lang.CrossTester); ok {
		runs = func(p string) bool { return x.MutationRuns(pkg, cov.Packages[p]) }
	}
	return runs
}

// newSelecting is selecting with l and pick if l can run only some tests;
// otherwise it is l, whose other abilities a wrapper would hide (PHP's
// vendor folder).
func newSelecting(l lang.Language, pick func(pkg string, funcs []string) lang.Language) lang.Language {
	if _, ok := l.(lang.TestsMutator); !ok {
		return l
	}
	return selecting{l, pick}
}

// selecting is a language adapter whose mutation run of a package's
// functions is pick's for them (#497): a run of several packages picks its
// tests per package.
type selecting struct {
	lang.Language
	pick func(pkg string, funcs []string) lang.Language
}

func (s selecting) Mutation(pkg string, funcs []string) ([]string, string) {
	return s.pick(pkg, funcs).Mutation(pkg, funcs)
}
