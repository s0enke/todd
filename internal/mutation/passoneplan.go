package mutation

import (
	"path/filepath"
	"slices"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/vcs"
)

// passOnePlan plans each of listed for the pass-one helper run of package dir
// pkg (#1094): against the covering tests of its statement's line, through
// the lines standing for it (Q102), that a mutation run of pkg runs, at the
// limit of their times (Q84); zero when one is untimed: the run's limit. A
// mutant no such test covers is left: it survives pass one without a run.
// One whose line nothing uses is in neither (#852).
func passOnePlan(vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string, pkg string, listed []lang.Mutant, cov lang.CoverageMap) (run []lang.PassOneMutant, left []lang.Mutant, problem string) {
	runs := func(p string) bool { return cov.Packages[p] == filepath.ToSlash(pkg) } // Go: only its own
	_, fulls, dropped, problem := plansOf(vcs, l, c, root, files, listed, func(int) lang.CoverageMap { return cov }, nil)
	if problem != "" {
		return nil, nil, problem
	}
	c.UnitTimeout = 0
	for i, m := range listed {
		if dropped[i] {
			continue
		}
		var units []lang.Unit
		var tests []string
		for _, u := range fulls[i].Among {
			if !runs(u.Package) {
				continue
			}
			units = append(units, u)
			if !slices.Contains(tests, u.Test) { // the name it runs by: the selection's (#1622)
				tests = append(tests, u.Test)
			}
		}
		if len(units) == 0 {
			left = append(left, m)
			continue
		}
		run = append(run, lang.PassOneMutant{Mutant: m, Tests: tests, ByChild: byChild(units, AtStatement(l, []byte(sourceOf(files, m, root)), m)), Limit: runner.UnitsLimit(c, units).UnitTimeout, CPULimit: runner.CPULimit(units)})
	}
	return run, left, problem
}

// passOneMutants are listed as the helper runs them with cov (#1094): each
// passOnePlan plans against its own covering tests, and each it leaves
// against tests at the run's limit, as without a map, so the stored report
// holds its verdict too.
func passOneMutants(vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string, pkg string, listed []lang.Mutant, cov lang.CoverageMap, tests []string) ([]lang.PassOneMutant, string) {
	run, left, problem := passOnePlan(vcs, l, c, root, files, pkg, listed, cov)
	for _, m := range left {
		run = append(run, lang.PassOneMutant{Mutant: m, Tests: tests})
	}
	return run, problem
}
