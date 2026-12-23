package passone

import (
	"maps"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/runner"
)

// A whole-package mutant run takes its CPU limit from the unmutated results
// of the test run port (#1789), so the helper measures no CPU baseline. Its
// detected and survived mutants are those of the wrapper, which asks for no
// CPU limit.
func TestWholePackageRunMeasuresNoCPUBaseline(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, map[string]string{
		"go.mod":            "module example.com/calc\n\ngo 1.24\n",
		"calc/calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n\nfunc Sign(n int) int {\n\tif n > 0 {\n\t\treturn 1\n\t}\n\treturn 0\n}\n",
		"calc/calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"add\")\n\t}\n}\n",
	})
	l := golang.Go{}
	metrics := filepath.Join(t.TempDir(), "metrics.jsonl")
	run := func(env ...string) (detected, survived map[lang.Mutant]bool) {
		t.Helper()
		c := runner.ConfigFrom(append(env, "GOFLAGS="))
		detected = map[lang.Mutant]bool{}
		parse := func(b []byte) ([]lang.Mutant, error) {
			killed, err := l.ParseMutation(b)
			for _, m := range killed {
				detected[m] = true
			}
			if err != nil {
				return nil, err
			}
			return l.ParseSurvivors(b)
		}
		survived, problem := mutation.SetBy(git.Adapter{}, l, mutation.NewSelection(l, c, root, mutation.SelectionFacts{}), c, parse, root, "calc", nil, nil)
		if problem != "" {
			t.Fatal(problem)
		}
		return detected, survived
	}

	detected, survived := run("TODD_PASS_ONE=helper", "TODD_METRICS="+metrics)
	wantDetected, wantSurvived := run("TODD_PASS_ONE=wrapper")

	if len(detected) == 0 || !maps.Equal(detected, wantDetected) {
		t.Errorf("detected by mutator: %v, want the wrapper's %v, some", byMutator(detected), byMutator(wantDetected))
	}
	if len(survived) == 0 || !maps.Equal(survived, wantSurvived) {
		t.Errorf("survived by mutator: %v, want the wrapper's %v, some", byMutator(survived), byMutator(wantSurvived))
	}
	stats := metricsNamed(t, metrics, "pass 1 stats")
	if len(stats) != 1 || stats[0]["cpuBaselines"] != 0.0 || stats[0]["cpuBaselineMs"] != 0.0 {
		t.Errorf("pass 1 stats %v; want one run with no CPU baseline", stats)
	}
}
