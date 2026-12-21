package mutation

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// TestSetPassOneLogsStats through SetBy (#1362): on the helper path a
// "pass 1 stats" line carries the package and the language's counts, and a
// "pass 1 type-check removed" line names each removed mutant (#1092,
// #1118, #1119).
func TestSetByPassOneLogsStats(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	argvs, log := filepath.Join(dir, "argvs"), filepath.Join(dir, "log")
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}, log, "echo 7 > pre"}
	l := statsReporting{preparingPassOne{base, resolveRun{script: "printf 'e e1\\nk k1\\n' > report"}}, lang.PassOneStats{
		Reruns: 2, OwnBuilds: 1, WholeFallback: true, TypeCheckRemoved: 3, TypeCheckMs: 5,
		TypeCheckProblem: "todd: cannot type-check calc: boom",
		TypeCheckRemovedMutants: []lang.PassOneRemoved{
			{File: "calc/calc.go", Line: 4, Mutator: "statement/remove", ID: "r1"},
			{File: "calc/calc.go", Line: 7, Mutator: "loop/condition", ID: "r2"},
		},
	}}
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}
	c.Metrics = filepath.Join(dir, "metrics.jsonl")

	if _, problem := SetBy(toddignore.VCS, l, plainSelection(l, c, root), c, parseStatus("e"), root, ".", nil, []string{"A"}); problem != "" {
		t.Fatal(problem)
	}

	lines := metricsNamed(t, c.Metrics, "pass 1 stats")
	if len(lines) != 1 || lines[0]["package"] != "." || lines[0]["reruns"] != float64(2) || lines[0]["ownBuilds"] != float64(1) || lines[0]["wholeFallback"] != true || lines[0]["typeCheckRemoved"] != float64(3) || lines[0]["typeCheckMs"] != float64(5) || lines[0]["typeCheckProblem"] != "todd: cannot type-check calc: boom" {
		t.Errorf("pass 1 stats lines = %v; want one for package . with reruns 2, ownBuilds 1, wholeFallback true, typeCheckRemoved 3, typeCheckMs 5, typeCheckProblem set", lines)
	}

	removed := metricsNamed(t, c.Metrics, "pass 1 type-check removed")
	want := []map[string]any{
		{"package": ".", "file": "calc/calc.go", "line": float64(4), "mutator": "statement/remove", "id": "r1"},
		{"package": ".", "file": "calc/calc.go", "line": float64(7), "mutator": "loop/condition", "id": "r2"},
	}
	if len(removed) != len(want) {
		t.Fatalf("pass 1 type-check removed lines = %v; want one per removed mutant (%d)", removed, len(want))
	}
	for i, w := range want {
		for k, v := range w {
			if removed[i][k] != v {
				t.Errorf("removed[%d][%q] = %v; want %v", i, k, removed[i][k], v)
			}
		}
	}
}

// TestSetPassOneLogsStatsMs through SetBy (#1362): the "pass 1 stats" line
// carries the package's pass-one wall time in ms (#1164).
func TestSetByPassOneLogsStatsMs(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	argvs, log := filepath.Join(dir, "argvs"), filepath.Join(dir, "log")
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}, log, "echo 7 > pre"}
	l := statsReporting{preparingPassOne{base, resolveRun{script: "sleep 0.2; printf 'e e1\\nk k1\\n' > report"}}, lang.PassOneStats{}}
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}
	c.Metrics = filepath.Join(dir, "metrics.jsonl")

	if _, problem := SetBy(toddignore.VCS, l, plainSelection(l, c, root), c, parseStatus("e"), root, ".", nil, []string{"A"}); problem != "" {
		t.Fatal(problem)
	}

	lines := metricsNamed(t, c.Metrics, "pass 1 stats")
	if ms, _ := lines[0]["ms"].(float64); len(lines) != 1 || ms < 200 {
		t.Errorf("pass 1 stats lines = %v; want one with ms >= 200, the helper's run", lines)
	}
}
