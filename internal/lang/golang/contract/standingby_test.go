package contract

import (
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// TestConstMutantMeetsItsUsesTest through SetBy (#1362): a const line no
// test can run survives pass one and is detected by the test of its use in
// another package, through Go's standing answer.
func TestConstMutantBySetByMeetsItsUsesTest(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"go.mod":          "module example.com/s\n\ngo 1.24\n",
		"calc/calc.go":    "package calc\n\nconst MaxListed = 10\n",
		"app/app.go":      "package app\n\nimport \"example.com/s/calc\"\n\nfunc List(xs []int) []int { return xs[:min(len(xs), calc.MaxListed)] }\n",
		"app/app_test.go": "package app\n\nimport \"testing\"\n\nfunc TestListCaps(t *testing.T) {\n\tif n := len(List(make([]int, 20))); n != 10 {\n\t\tt.Fatal(n)\n\t}\n}\n",
	})
	l := golang.Go{}
	c := runner.ConfigFrom([]string{"GOFLAGS="})
	s := mutation.BoundSelection(testruntest.MapOf(lang.CoverageMap{}), l, c, root, nil, mutation.SelectionFacts{})
	survivors, problem := mutation.SetBy(runwire.Broker, git.Adapter{}, l, s, c, l.ParseSurvivors, root, "calc", map[string]string{}, nil)
	if problem != "" {
		t.Fatal(problem)
	}
	var mutants []lang.Mutant
	for m := range survivors {
		if m.File == "calc/calc.go" && m.Line == 3 {
			mutants = append(mutants, m)
		}
	}
	if len(mutants) == 0 {
		t.Fatalf("no mutant of MaxListed survives pass one: %v", survivors)
	}

	left, by, problem := mutation.DetectedBy(runwire.Broker, git.Adapter{}, l, c, root, map[string]string{}, mutants)

	if problem != "" || len(left) != 0 {
		t.Fatalf("left %v (%s), want each detected", left, problem)
	}
	for _, m := range mutants {
		if by[m] != (lang.UnitID{"example.com/s/app", "TestListCaps"}) {
			t.Errorf("%s detected by %q, want app's TestListCaps", m.Mutator, by[m])
		}
	}
}
