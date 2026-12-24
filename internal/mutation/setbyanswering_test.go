package mutation

import (
	"slices"
	"time"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// setByAnswering is SetBy with a test run port that answers with a pass, a
// time and a CPU time for each test of package pkg, so the run can take the
// pass-one helper path (#1791): the units of s's map, or one unit without a
// map.
func setByAnswering(l lang.Language, s Selection, c runner.Config, parse func([]byte) ([]lang.Mutant, error), root, pkg string, files map[string]string, funcs []string) (map[lang.Mutant]bool, string) {
	units := slices.Clone(s.f.Map.Units)
	if units == nil {
		units = []lang.Unit{{Package: pkg, Test: "test_add", Elapsed: time.Second}}
	}
	for i := range units {
		units[i].CPU = time.Second
	}
	port := &testruntest.Maps{A: testrun.MapA{Map: lang.CoverageMap{Packages: map[string]string{pkg: pkg}, Units: units}}}
	set, _, problem := setByAsking(port, git.Adapter{}, l, s, c, parse, root, pkg, files, funcs)
	return set, problem
}
