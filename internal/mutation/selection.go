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
