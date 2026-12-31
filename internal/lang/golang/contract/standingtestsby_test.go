package contract

import (
	"strings"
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

// TestConstMutantMeetsTheTestNamingIt through SetBy (#1362): a const only a
// test in another package names survives pass one and is detected by one
// of that test's data sets.
func TestConstMutantBySetByMeetsTheTestNamingIt(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/s\n\ngo 1.24\n",
		"calc/calc.go": "package calc\n\nconst MaxListed = 10\n",
		"app/app.go":   "package app\n",
		"app/app_test.go": "package app\n\nimport (\n\t\"testing\"\n\n\t\"example.com/s/calc\"\n)\n\n" +
			"func TestMaxListed(t *testing.T) {\n" +
			"\tt.Run(\"ten\", func(t *testing.T) {\n\t\tif calc.MaxListed != 10 {\n\t\t\tt.Fatal(calc.MaxListed)\n\t\t}\n\t})\n" +
			"\tt.Run(\"double\", func(t *testing.T) {\n\t\tif calc.MaxListed*2 != 20 {\n\t\t\tt.Fatal(calc.MaxListed)\n\t\t}\n\t})\n}\n",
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
		if by[m][0] != "example.com/s/app" || !strings.HasPrefix(by[m][1], "TestMaxListed/") {
			t.Errorf("%s detected by %q, want a data set of app's TestMaxListed", m.Mutator, by[m])
		}
	}
}
