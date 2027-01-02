package passone

import (
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// A mutant on a case line runs against the tests that reach its switch
// (#1094, #1088). Only TestOther detects a changed case value, and it falls
// through the case: the cover tool counts no block of that line for it.
// TestFive runs the case's body, so by the line alone it would be the
// mutants' only covering test, and it passes with each of them. The run
// names Name: a run of every function is not planned for each mutant.
func TestPassOneDetectsACaseLineByAFallThrough(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, map[string]string{
		"go.mod":            "module example.com/calc\n\ngo 1.24\n",
		"calc/calc.go":      "package calc\n\nfunc Name(n int) string {\n\tswitch n {\n\tcase 5:\n\t\treturn \"five\"\n\t}\n\treturn \"other\"\n}\n",
		"calc/calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestFive(t *testing.T) {\n\tif Name(5) == \"\" {\n\t\tt.Fatal(\"no name\")\n\t}\n}\n\nfunc TestOther(t *testing.T) {\n\tif Name(4) != \"other\" || Name(6) != \"other\" {\n\t\tt.Fatal(\"other\")\n\t}\n}\n",
	})
	l := golang.Go{}
	a := runwire.Maps(runwire.Kept, git.Adapter{}, l, runner.ConfigFrom([]string{"GOFLAGS="})).Map(testrun.MapQ{Root: root})
	if a.Problem != "" {
		t.Fatal(a.Problem)
	}
	heard := &domaineventtest.Memory{}
	c := runner.ConfigFrom([]string{"TODD_PASS_ONE=helper", "GOFLAGS="})
	c.Events = heard
	onCase := func(ms []lang.Mutant) map[string]int {
		n := map[string]int{}
		for _, m := range ms {
			if m.Line == 5 && (m.Mutator == "numbers/incrementer" || m.Mutator == "numbers/decrementer") {
				n[m.Mutator]++
			}
		}
		return n
	}
	var detected, survived map[string]int
	parse := func(b []byte) ([]lang.Mutant, error) {
		killed, err := l.ParseMutation(b)
		if err != nil {
			return nil, err
		}
		left, err := l.ParseSurvivors(b)
		detected, survived = onCase(killed), onCase(left)
		return left, err
	}

	_, problem := mutation.SetBy(runwire.Broker, git.Adapter{}, l, mutation.BoundSelection(testruntest.MapOf(a.Map), l, c, root, nil, mutation.SelectionFacts{}), c, parse, root, "calc", nil, []string{"Name"})

	if problem != "" {
		t.Fatal(problem)
	}
	if detected["numbers/incrementer"] != 1 || detected["numbers/decrementer"] != 1 || len(survived) != 0 {
		t.Errorf("case line mutants detected %v, survived %v; want both number mutants detected", detected, survived)
	}
	if whole := eventsOf[domainevent.TestsSelected](heard); len(whole) != 0 {
		t.Errorf("the run of Name fell back to every test: %+v", whole)
	}
	runs := eventsOf[domainevent.PassOneRunPlanned](heard)
	if len(runs) != 1 || runs[0].Path != "helper" || runs[0].Whole {
		t.Errorf("pass 1 runs %+v, want one of Name through the helper", runs)
	}
}
