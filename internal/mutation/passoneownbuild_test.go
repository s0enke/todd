package mutation

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// logPassOneStats logs one "pass 1 own build" line per mutant the helper sent
// to a build of its own (#1165), naming it by file, line, mutator and id with
// its fallback kind, so the metrics say which kinds the own builds cost.
func TestLogPassOneStatsOwnBuilds(t *testing.T) {
	po := statsReporting{stats: lang.PassOneStats{OwnBuilds: 2, OwnBuildMutants: []lang.PassOneOwnBuild{
		{File: "calc/calc.go", Line: 3, Mutator: "arithmetic/base", ID: "a", Kind: "constant context"},
		{File: "calc/sign.go", Line: 7, Mutator: "conditionals/negation", ID: "b", Kind: "no overlay replace"},
	}}}
	var c runner.Config
	c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

	logPassOneStats(po, nil, c, "calc", 1)

	got := metricsNamed(t, c.Metrics, "pass 1 own build")
	want := []map[string]any{
		{"package": "calc", "file": "calc/calc.go", "line": float64(3), "mutator": "arithmetic/base", "id": "a", "kind": "constant context"},
		{"package": "calc", "file": "calc/sign.go", "line": float64(7), "mutator": "conditionals/negation", "id": "b", "kind": "no overlay replace"},
	}
	if len(got) != len(want) {
		t.Fatalf("pass 1 own build lines = %v; want one per own-build mutant (%d)", got, len(want))
	}
	for i, w := range want {
		for k, v := range w {
			if got[i][k] != v {
				t.Errorf("own build[%d][%q] = %v; want %v", i, k, got[i][k], v)
			}
		}
	}
}
