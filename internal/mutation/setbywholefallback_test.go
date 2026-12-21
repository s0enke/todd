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

// setByWholeFallbackLines is wholeFallbackLines through SetBy (#1362).
func setByWholeFallbackLines(t *testing.T, stats lang.PassOneStats) []map[string]any {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	argvs, log := filepath.Join(dir, "argvs"), filepath.Join(dir, "log")
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}, log, "echo 7 > pre"}
	l := statsReporting{preparingPassOne{base, resolveRun{script: "printf 'e e1\\nk k1\\n' > report"}}, stats}
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}
	c.Metrics = filepath.Join(dir, "metrics.jsonl")

	if _, problem := SetBy(toddignore.VCS, l, plainSelection(l, c, root), c, parseStatus("e"), root, ".", nil, []string{"A"}); problem != "" {
		t.Fatal(problem)
	}
	return metricsNamed(t, c.Metrics, "pass 1 whole fallback")
}

// TestSetPassOneLogsWholeFallbackOutput through SetBy (#1362): a whole
// fallback logs a "pass 1 whole fallback" line with the head of the failed
// one build's output (#1266).
func TestSetByPassOneLogsWholeFallbackOutput(t *testing.T) {
	lines := setByWholeFallbackLines(t, lang.PassOneStats{WholeFallback: true, WholeFallbackOutput: []string{"# example.com/calc", "sw_calc.go:3:2: undefined: x"}})

	if len(lines) != 1 || lines[0]["package"] != "." || lines[0]["output"] != "# example.com/calc\nsw_calc.go:3:2: undefined: x" {
		t.Errorf("pass 1 whole fallback lines = %v; want one for package . with the build's output", lines)
	}
}

// TestSetPassOneNoWholeFallbackLine through SetBy (#1362): a one build that
// compiled logs no whole fallback line (#1266).
func TestSetByPassOneNoWholeFallbackLine(t *testing.T) {
	if lines := setByWholeFallbackLines(t, lang.PassOneStats{}); len(lines) != 0 {
		t.Errorf("pass 1 whole fallback lines = %v; want none", lines)
	}
}
