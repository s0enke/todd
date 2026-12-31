package passonererun

import (
	"bytes"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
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

// TestRerunMatchesTheWrapper through SetBy (#1362): the helper and the
// wrapper both detect Count's one spinning mutant, so the killed and
// survivor sets agree. The helper ends the spin at its CPU limit and kills
// it with no rerun alone (#1047), where it used to time out and rerun
// (#1092).
func TestRerunBySetByMatchesTheWrapper(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, map[string]string{
		"go.mod":            "module example.com/calc\n\ngo 1.24\n",
		"calc/calc.go":      "package calc\n\nfunc Count(n int) int {\n\tc := 0\n\tfor c < n {\n\t\tc++\n\t}\n\treturn c\n}\n",
		"calc/calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestCount(t *testing.T) {\n\tif Count(3) != 3 {\n\t\tt.Fatal(\"Count\")\n\t}\n}\n",
	})
	l := golang.Go{}
	metrics := filepath.Join(t.TempDir(), "metrics.jsonl")
	run := func(env []string) (killed, survived map[lang.Mutant]bool) {
		t.Helper()
		c := runner.ConfigFrom(env)
		c.Cache = t.TempDir()
		c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
		s := mutation.BoundSelection(testruntest.MapOf(lang.CoverageMap{}), l, c, root, nil, mutation.SelectionFacts{})
		set := func(parse func([]byte) ([]lang.Mutant, error)) map[lang.Mutant]bool {
			out, problem := mutation.SetBy(runwire.Broker, git.Adapter{}, l, s, c, parse, root, "calc", nil, nil)
			if problem != "" {
				t.Fatal(problem)
			}
			return out
		}
		return set(l.ParseMutation), set(l.ParseSurvivors)
	}
	killedOff, survOff := run([]string{"TODD_PASS_ONE=wrapper", "GOFLAGS="})
	killedOn, survOn := run([]string{"TODD_PASS_ONE=helper", "TODD_METRICS=" + metrics, "GOFLAGS="})

	if !maps.Equal(killedOff, killedOn) {
		t.Errorf("killed differ: wrapper %v, helper %v", ids(killedOff), ids(killedOn))
	}
	if !maps.Equal(survOff, survOn) {
		t.Errorf("survivors differ: wrapper %v, helper %v", ids(survOff), ids(survOn))
	}
	if len(killedOn) == 0 || len(survOn) == 0 {
		t.Fatalf("want both a killed and a surviving mutant; killed %d, survived %d", len(killedOn), len(survOn))
	}
	b, err := os.ReadFile(metrics)
	if err != nil {
		t.Fatal(err)
	}
	cpuLimited := -1
	for d := json.NewDecoder(bytes.NewReader(b)); d.More(); {
		var m map[string]any
		if err := d.Decode(&m); err != nil {
			t.Fatal(err)
		}
		if n, ok := m["cpuLimited"].(float64); ok && m["msg"] == "pass 1 stats" && int(n) > cpuLimited {
			cpuLimited = int(n)
		}
	}
	if n := reruns(t, metrics); cpuLimited < 1 || n != 0 {
		t.Errorf("helper logged cpuLimited %d, reruns %d; want at least one CPU-limited mutant and no rerun", cpuLimited, n)
	}
}
