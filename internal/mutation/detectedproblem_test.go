package mutation

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// A problem on one mutant keeps what the others found (#1271): mutants 1
// and 3 are logged and the killer of 1 saved, and the problem of 2, whose
// diff does not apply, is still returned.
func TestDetectedKeepsResultsPastAProblem(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\tadd 2 3\n}\n",
	})
	caught := lang.Mutant{ID: "m1", File: "calc.toy", Line: 2, Mutator: "statement/remove", Diff: "@@ -2 +2 @@\n-\techo $(($1 + $2))\n+:\n"}
	broken := lang.Mutant{ID: "m2", File: "calc.toy", Line: 2, Mutator: "statement/remove", Diff: "@@ -2 +2 @@\n-nope\n+:\n"}
	survivor := lang.Mutant{ID: "m3", File: "calc.toy", Line: 5, Mutator: "statement/remove", Diff: "@@ -5 +5 @@\n-\techo $(($1 - $2))\n+:\n"}
	k := addCaught{passTwoUnits{log: filepath.Join(t.TempDir(), "runs.log")}}
	c := runner.LoadConfig()
	c.Cache = t.TempDir()
	c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")
	c.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}
	cov := lang.CoverageMap{Units: []lang.Unit{{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 1, To: 6}}}}, Packages: map[string]string{".": "."}}

	_, _, problem := detectedIn(toddignore.VCS, k, c, root, map[string]string{}, []lang.Mutant{caught, broken, survivor}, func(int) lang.CoverageMap { return cov })

	var logged []string
	for _, m := range metricsNamed(t, c.Metrics, "pass 2 mutant") {
		logged = append(logged, m["id"].(string))
	}
	if !strings.Contains(problem, "could not apply") || !slices.Equal(logged, []string{"m1", "m3"}) || covcache.LoadKillers(root)["m1"] == (lang.UnitID{}) {
		t.Errorf("problem %q, logged %v, killers %v; want the problem, m1 and m3 logged, m1's killer saved", problem, logged, covcache.LoadKillers(root))
	}
}
