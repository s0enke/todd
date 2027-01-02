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

// TestPassOneMatchesTheWrapper through SetBy (#1362): the pass-one helper
// leaves the same killed and survivor sets as the wrapper, its one build
// stands with the type check run, and the const Max builds on its own
// (#1090, #1091, #1119).
func TestPassOneBySetByMatchesTheWrapper(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, map[string]string{
		"go.mod":            "module example.com/calc\n\ngo 1.24\n",
		"calc/calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n\nfunc Sign(n int) int {\n\tif n > 0 {\n\t\treturn 1\n\t}\n\treturn 0\n}\n\nfunc Decl(a, b int) int { s := a + b; return s * 2 }\n\nfunc Loop(n int) int { t := 0; for i := 0; i < n; { t++; n-- }; return t }\n\nconst Max = 100\n",
		"calc/calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"add\")\n\t}\n}\n\nfunc TestMax(t *testing.T) {\n\tif Max != 100 {\n\t\tt.Fatal(\"max\")\n\t}\n}\n",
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
		t.Fatal("no pass 1 stats told; the checks below would pass vacuously")
	}
	own := 0
	for _, s := range stats {
		own += s.OwnBuilds
		if s.WholeFallback {
			t.Errorf("pass 1 stats told WholeFallback true; want false, the one build stands")
		}
		if s.TypeCheckProblem != "" {
			t.Errorf("pass 1 stats told TypeCheckProblem %q; want none, the check ran", s.TypeCheckProblem)
		}
	}
	if own == 0 {
		t.Errorf("pass 1 stats told no own build; want Max's mutants each in their own build")
	}
}
