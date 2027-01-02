package passone

import (
	"maps"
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
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// TestPassOneVetMatchesTheWrapper through SetBy (#1362): a mutant go test's
// vet rejects builds on its own, the rest of the package stays switched,
// and the verdicts agree with the wrapper's (#1272).
func TestPassOneVetBySetByMatchesTheWrapper(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, map[string]string{
		"go.mod":            "module example.com/calc\n\ngo 1.24\n",
		"calc/calc.go":      "package calc\n\nfunc Either(a int) bool {\n\treturn a == 1 || a == 5\n}\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
		"calc/calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestEither(t *testing.T) {\n\tif !Either(1) || Either(3) {\n\t\tt.Fatal(\"either\")\n\t}\n}\n",
	})
	l := golang.Go{}
	set := func(c runner.Config, parse func([]byte) ([]lang.Mutant, error)) map[lang.Mutant]bool {
		t.Helper()
		out, problem := mutation.SetBy(runwire.Broker, git.Adapter{}, l, mutation.BoundSelection(testruntest.MapOf(lang.CoverageMap{}), l, c, root, nil, mutation.SelectionFacts{}), c, parse, root, "calc", nil, nil)
		if problem != "" {
			t.Fatal(problem)
		}
		return out
	}
	off := runner.ConfigFrom([]string{"TODD_PASS_ONE=wrapper", "GOFLAGS="})
	on := runner.ConfigFrom([]string{"TODD_PASS_ONE=helper", "GOFLAGS="})
	heard := &domaineventtest.Memory{}
	on.Events = heard

	killedOff, killedOn := set(off, l.ParseMutation), set(on, l.ParseMutation)
	survOff, survOn := set(off, l.ParseSurvivors), set(on, l.ParseSurvivors)

	if !maps.Equal(killedOff, killedOn) {
		t.Errorf("killed differ by mutator: helper %v, wrapper %v", byMutator(killedOn), byMutator(killedOff))
	}
	if !maps.Equal(survOff, survOn) {
		t.Errorf("survivors differ by mutator: helper %v, wrapper %v", byMutator(survOn), byMutator(survOff))
	}
	if len(killedOn) == 0 || len(survOn) == 0 {
		t.Fatalf("want both a killed and a surviving mutant; killed %d, survived %d", len(killedOn), len(survOn))
	}

	stats := eventsOf[domainevent.PassOneStatsRead](heard)
	if len(stats) == 0 {
		t.Fatal("no pass 1 stats told; the check below would pass vacuously")
	}
	for _, s := range stats {
		if s.WholeFallback {
			t.Errorf("pass 1 stats told WholeFallback true; want false, the vetted one build stands")
		}
	}
	vetted := false
	own := eventsOf[domainevent.MutantBuiltAlone](heard)
	for _, o := range own {
		if o.Kind == "vet finding" {
			vetted = true
		}
	}
	if !vetted {
		t.Errorf("no mutant built alone for a vet finding in %+v; want the && mutant on its own", own)
	}
}
