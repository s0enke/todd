package golang

import (
	"slices"
	"testing"
)

// MutantList is the mutation run of the same mutants, with `true` as each
// mutant's test (#223): no test runs and every mutant lands under killed
// (research/one-pass-poc.md). Same tool and config as Mutation, same
// functions and package; nothing to time.
func TestMutantListRunsNoTests(t *testing.T) {
	mutation, _ := Go{}.Mutation("calc", nil)
	tool := mutation[:4] // sh -c <mutagoRun> sh
	for _, c := range []struct {
		funcs []string
		want  []string
	}{
		{nil, append(slices.Clone(tool), "--exec=true", "./calc")},
		{[]string{"Add", "Sub"}, append(slices.Clone(tool), "--exec=true", "--match=^(Add|Sub)$", "./calc")},
	} {
		argv, report := Go{}.MutantList("calc", c.funcs)
		if !slices.Equal(argv, c.want) || report != "report.json" {
			t.Errorf("MutantList(calc, %v) = %q, %q; want %q, report.json", c.funcs, argv, report, c.want)
		}
	}
}
