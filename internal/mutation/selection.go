package mutation

import (
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testedit"
)

// TestsRunning is l with mutation runs of only the tests that ran funcs,
// per the coverage map, and the tests the edit of file changes or adds
// (#497): no other test runs a mutant of funcs. Of those, only the tests a
// mutation run of package dir pkg can run: the package's own, or any with
// lang.CrossTester (#477). Each mutant stops after pass two's limit for those
// selected tests (Q82, #1066): twice their times in the coverage map plus
// 10 s, counting only the selected tests and not every unit of the package,
// and not mutago's own limit from their shorter real run. A selected test the
// map has not timed yet (one the edit adds or renames) widens the limit to the
// whole package's, as before #1066; a new test slower than the package's map
// times can still be cut short (known gap) (#1066). It is l if the map fails
// (it only saves time), a selected test present in the map has no time in it,
// or none ran funcs.
func TestsRunning(l lang.Language, c runner.Config, root, pkg, file, content string, funcs []string) lang.Language {
	cov, problem := runner.UnitsMap(l, c, root, nil)
	if problem != "" { // the fallback to every test shows in the metrics (#1326)
		c.LogLine("selection", "package", pkg, "problem", problem)
	}
	return TestsRunningIn(l, c, cov, root, pkg, file, content, funcs)
}

// TestsRunningIn is TestsRunning with the coverage map cov, e.g. of the
// tree after a production edit (#496): a test the cycle added may run only
// there.
func TestsRunningIn(l lang.Language, c runner.Config, cov lang.CoverageMap, root, pkg, file, content string, funcs []string) lang.Language {
	runs := runsIn(cov, pkg, l)
	of, edited := testedit.EditedTests(cov, file, root, l, content)
	tests := map[string]bool{}
	if runs(of) { // tests the run of pkg cannot run never run here
		for _, name := range edited {
			tests[name] = true
		}
	}
	var units []lang.Unit
	ran := false
	for _, u := range cov.Units {
		if !runs(u.Package) {
			continue
		}
		units = append(units, u)
		for f, lines := range covcache.RanBy([]lang.Unit{u}, u.Package, nil) {
			if filepath.Dir(f) != pkg || l.Classify(f) != lang.Production {
				continue
			}
			src, _ := os.ReadFile(filepath.Join(root, f)) // unreadable: no function ran
			// cov is of root's tree with file's edit (#620): file's lines are content's, not the disk's.
			if f == filepath.Clean(file) {
				src = []byte(content)
			}
			names, _ := l.ChangedFuncs(src, lines)
			if slices.ContainsFunc(names, func(n string) bool { return slices.Contains(funcs, n) }) {
				tests[lang.TopTest(u.Test)], ran = true, true
			}
		}
	}
	// The mutant's limit is the limit of the tests it runs — the selected
	// ones — not of the whole package (#1066): a slow test that does not run
	// funcs never runs the mutant, so its time must not stretch the limit.
	var selected []lang.Unit
	timed := map[string]bool{}
	for _, u := range units {
		top := lang.TopTest(u.Test)
		timed[top] = true
		if tests[top] {
			selected = append(selected, u)
		}
	}
	limit := runner.UnitsLimit(c, selected).UnitTimeout
	for name := range tests {
		if !timed[name] { // a selected test the map has not timed (one the edit adds or renames): widen to the whole package, as before #1066 (a slower new test can still be cut short, a known gap)
			limit = runner.UnitsLimit(c, units).UnitTimeout
		}
	}
	if !ran || limit == 0 {
		return l
	}
	r := Running(l, slices.Sorted(maps.Keys(tests)), limit)
	if rr, ok := r.(running); ok {
		rr.cov = cov
		return rr
	}
	return r
}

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

// Selecting is selecting with l and pick if l can run only some tests;
// otherwise it is l, whose other abilities a wrapper would hide (PHP's
// vendor folder).
func Selecting(l lang.Language, pick func(pkg string, funcs []string) lang.Language) lang.Language {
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
