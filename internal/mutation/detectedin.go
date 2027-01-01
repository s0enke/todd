package mutation

import (
	"maps"
	"path/filepath"
	"slices"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/vcs"
)

// DetectedIn is DetectedBy with the coverage map cov: each mutant meets
// only the units of cov that ran its statement, less those the detection
// map (#658, Q94) records as not detecting it under the same production
// code and test id. A mutant that survives a run records every unit that
// ran it; a run that detects it or times out records nothing. A
// confirmation run (Q89) reads nothing. The "pass 2 mutant" lines and
// the survivors of one call are in (file, line, id) order, whichever run
// ends first and whatever order pass one's set gave (#1889).
func DetectedIn(vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string, mutants []lang.Mutant, cov lang.CoverageMap) ([]lang.Mutant, map[lang.Mutant]lang.UnitID, string) {
	mutants = lang.OrderedMutants(mutants)
	ider, ok := l.(testIDer)
	if !ok || c.Outcomes == nil { // no answer is kept: the test ids are not worth their parse
		return detectedIn(vcs, l, c, root, files, mutants, func(int) lang.CoverageMap { return cov })
	}
	kept := runner.Answers(vcs, c)
	production := &testrun.View{Without: func(path string) bool { return l.Classify(path) == lang.Test }}
	question := func(m lang.Mutant) testrun.PassTwoQ {
		return testrun.PassTwoQ{Root: root, Files: files, View: production, File: m.File, Mutant: m.ID}
	}
	idOf := unitIDs(l, ider, root, cov, files)
	undetected := make([]map[string]bool, len(mutants))
	covs := make([]lang.CoverageMap, len(mutants))
	for i, m := range mutants {
		undetected[i] = map[string]bool{}
		for _, id := range kept.PassTwo(question(m)) {
			undetected[i][id] = true
		}
		covs[i] = cov
		covs[i].Units = slices.DeleteFunc(slices.Clone(cov.Units), func(u lang.Unit) bool { return undetected[i][idOf(u)] })
	}
	left, by, fulls, problem := detectedPlanned(vcs, l, c, root, files, mutants, func(i int) lang.CoverageMap { return covs[i] })
	for i, m := range mutants {
		if !slices.Contains(left, m) { // detected, timed out or a problem (no survivors): nothing to record
			continue
		}
		for _, u := range fulls[i].Among { // the units that met it
			if id := idOf(u); id != "" {
				undetected[i][id] = true
			}
		}
		kept.KeepPassTwo(question(m), slices.Sorted(maps.Keys(undetected[i])))
	}
	return left, by, problem
}

// unitIDs gives each unit of cov its test id (#656), by its top-level test
// in its package dir with files in place; "" if the package's test files
// do not parse.
func unitIDs(l lang.Language, ider testIDer, root string, cov lang.CoverageMap, files map[string]string) func(lang.Unit) string {
	byDir := map[string]map[string]string{}
	return func(u lang.Unit) string {
		dir := filepath.FromSlash(cov.Packages[u.Package])
		ids, ok := byDir[dir]
		if !ok {
			ids, _ = packageTestIDs(l, ider, root, dir, files)
			byDir[dir] = ids
		}
		return ids[lang.TopTest(u.Test)]
	}
}
