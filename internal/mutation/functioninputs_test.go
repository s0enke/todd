package mutation

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// inputsCheck is a callsCheck whose run has files over its tree.
type inputsCheck struct {
	*callsCheck
	over map[string]string
}

func (r inputsCheck) lines(t *testing.T) []string {
	t.Helper()
	cov := lang.CoverageMap{Packages: map[string]string{"example/calc": "calc"}, Units: []lang.Unit{r.unit}}
	r.facts.LastGreen = cov
	s := BoundSelection(testruntest.MapOf(cov), r.k, r.c, r.root, nil, r.facts)
	targets := map[string]cycle.Target{"calc": {Funcs: []string{"add"}}}
	r.c.Outcomes = &runner.OutcomeCache{Lang: r.k, Root: r.root}
	if _, problem := PassOneMappedBy(runwire.Broker, git.Adapter{}, targets, r.k, s, r.c, r.root, r.over, func(lang.Mutant) bool { return true }); problem != "" {
		t.Fatal(problem)
	}
	all := functionLines(t, r.c.Metrics)
	lines := all[r.logged:]
	r.logged = len(all)
	return lines
}

// A linked file that the edit gives over the tree counts as the edit has it
// (#2069).
func TestTheFunctionKeyReadsTheFilesOverTheTree(t *testing.T) {
	r := inputsCheck{newCallsCheck(t), map[string]string{}}
	r.lines(t)
	r.over["lib/lib.toy"] = "used() {\n\techo 9\n}\nunused() {\n\techo 2\n}\n"
	if got, want := r.lines(t), []string{"miss functions add"}; !slices.Equal(got, want) {
		t.Errorf("lines %q, want %q", got, want)
	}
}

// A data file outside the linked packages stays in the key if a test read it
// (#2069).
func TestTheFunctionKeyHoldsADataFileThatATestRead(t *testing.T) {
	r := inputsCheck{newCallsCheck(t), map[string]string{}}
	r.write(t, "other/x.txt", "1\n")
	r.unit.Read = &lang.Reads{Files: []string{"other/x.txt"}}
	r.lines(t)
	r.write(t, "other/x.txt", "2\n")
	if got, want := r.lines(t), []string{"miss functions add"}; !slices.Equal(got, want) {
		t.Errorf("lines %q, want %q", got, want)
	}
}

// The ids of the tests hold a helper in a test file of the package. Nothing
// holds one in a test file of another package, so the wider key counts (#2069).
func TestTheFunctionKeyAndAHelperInATestFile(t *testing.T) {
	for _, tc := range []struct {
		file string
		want []string
	}{
		{"calc/calc_test.toy", []string{"miss functions add"}},
		{"lib/lib_test.toy", []string{"functions not used add  test test_add could call function helper of lib/lib_test.toy, which no linked file has", "miss reach add"}},
	} {
		t.Run(tc.file, func(t *testing.T) {
			r := inputsCheck{newCallsCheck(t), map[string]string{}}
			r.facts.Calls.Of["calc"]["test_add"][lang.Function{File: tc.file, Name: "helper"}] = true
			if got := r.lines(t); !slices.Equal(got, tc.want) {
				t.Errorf("lines %q, want %q", got, tc.want)
			}
		})
	}
}
