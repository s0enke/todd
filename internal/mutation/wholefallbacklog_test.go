package mutation

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// wholeFallbackLines runs the helper path with stats and returns its
// "pass 1 whole fallback" metrics lines.
func wholeFallbackLines(t *testing.T, stats lang.PassOneStats) []map[string]any {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	argvs, log := filepath.Join(dir, "argvs"), filepath.Join(dir, "log")
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}, log, "echo 7 > pre"}
	l := statsReporting{preparingPassOne{base, resolveRun{script: "printf 'e e1\\nk k1\\n' > report"}}, stats}
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}
	c.Metrics = filepath.Join(dir, "metrics.jsonl")

	if _, problem := Set(l, l, c, parseStatus("e"), root, ".", nil, []string{"A"}); problem != "" {
		t.Fatal(problem)
	}
	return metricsNamed(t, c.Metrics, "pass 1 whole fallback")
}

// A whole fallback logs a "pass 1 whole fallback" line with the head of the
// failed one build's output (#1266), so the metrics show why the switched
// package did not compile.
func TestSetPassOneLogsWholeFallbackOutput(t *testing.T) {
	lines := wholeFallbackLines(t, lang.PassOneStats{WholeFallback: true, WholeFallbackOutput: []string{"# example.com/calc", "sw_calc.go:3:2: undefined: x"}})

	if len(lines) != 1 || lines[0]["package"] != "." || lines[0]["output"] != "# example.com/calc\nsw_calc.go:3:2: undefined: x" {
		t.Errorf("pass 1 whole fallback lines = %v; want one for package . with the build's output", lines)
	}
}

// A one build that compiled logs no whole fallback line (#1266).
func TestSetPassOneNoWholeFallbackLine(t *testing.T) {
	if lines := wholeFallbackLines(t, lang.PassOneStats{}); len(lines) != 0 {
		t.Errorf("pass 1 whole fallback lines = %v; want none", lines)
	}
}
