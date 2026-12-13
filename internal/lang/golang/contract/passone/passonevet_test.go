package passone

import (
	"maps"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/runner"
)

// A mutant go test's vet rejects does not fall the package back whole
// (#1272): expression/logical turns a == 1 || a == 5 into a && vet's bools
// check flags, so the one build fails; the helper vets it, builds that
// mutant on its own, and the rest of the package stays switched. The
// verdicts agree with the wrapper's. The constants are far apart so that no
// numbers mutant makes the two sides equal: vet flags a == 2 || a == 2 in an
// own build, but the one build switches the literal in a closure where vet
// cannot see it.
func TestPassOneVetMatchesTheWrapper(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, map[string]string{
		"go.mod":            "module example.com/calc\n\ngo 1.24\n",
		"calc/calc.go":      "package calc\n\nfunc Either(a int) bool {\n\treturn a == 1 || a == 5\n}\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
		"calc/calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestEither(t *testing.T) {\n\tif !Either(1) || Either(3) {\n\t\tt.Fatal(\"either\")\n\t}\n}\n",
	})
	l := golang.Go{}
	metrics := filepath.Join(t.TempDir(), "metrics.jsonl")
	set := func(env []string, parse func([]byte) ([]lang.Mutant, error)) map[lang.Mutant]bool {
		t.Helper()
		out, problem := mutation.Set(l, l, runner.ConfigFrom(env), parse, root, "calc", nil, nil)
		if problem != "" {
			t.Fatal(problem)
		}
		return out
	}
	off := []string{"TODD_PASS_ONE=wrapper", "GOFLAGS="}
	on := []string{"TODD_PASS_ONE=helper", "TODD_METRICS=" + metrics, "GOFLAGS="}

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

	stats := metricsNamed(t, metrics, "pass 1 stats")
	if len(stats) == 0 {
		t.Fatal("no pass 1 stats line logged; the check below would pass vacuously")
	}
	for _, s := range stats {
		if s["wholeFallback"] == true {
			t.Errorf("pass 1 stats logged wholeFallback true; want false, the vetted one build stands")
		}
	}
	vetted := false
	own := metricsNamed(t, metrics, "pass 1 own build")
	for _, o := range own {
		if o["kind"] == "vet finding" {
			vetted = true
		}
	}
	if !vetted {
		t.Errorf("no pass 1 own build logged as a vet finding in %v; want the && mutant on its own", own)
	}
}
