package mutation

import (
	"slices"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
)

// unmutatedCPU asks m for the unmutated result of each test that a mutant
// run of package pkg runs, on root with files set (#1789). It is the CPU
// limit of that run by Q84's rule on the results' CPU times, zero if one has
// none. A failed result is a problem. A failure that no run of this tree
// gave does not count as a result: m is asked once more, to run that test.
func unmutatedCPU(m testrun.Maps, l lang.Language, root string, files map[string]string, pkg string) (time.Duration, string) {
	q := testrun.MapQ{Root: root, Files: files}
	a := m.Map(q)
	units, failed := unmutatedIn(a.Map, l, pkg)
	q.Also = slices.DeleteFunc(slices.Clone(failed), func(u lang.Unit) bool {
		return slices.ContainsFunc(a.Ran, func(r lang.Unit) bool { return r.Package == u.Package && r.Test == u.Test })
	})
	if len(q.Also) > 0 {
		a = m.Map(q)
		units, failed = unmutatedIn(a.Map, l, pkg)
	}
	if a.Problem != "" {
		return 0, a.Problem
	}
	if len(failed) > 0 {
		return 0, "todd: the tests of " + pkg + " fail unmutated"
	}
	return runner.CPULimit(units), ""
}

// unmutatedIn are the units of cov that a mutant run of package pkg runs,
// and those of them that failed.
func unmutatedIn(cov lang.CoverageMap, l lang.Language, pkg string) (units, failed []lang.Unit) {
	runs := runsIn(cov, pkg, l)
	for _, u := range cov.Units {
		if !runs(u.Package) {
			continue
		}
		units = append(units, u)
		if u.Failed {
			failed = append(failed, u)
		}
	}
	return units, failed
}
