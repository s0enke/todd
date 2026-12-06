package mutation

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/runner"
)

// The pass-one run line says which executor ran the pass: path=wrapper for the
// mutation tool's own run (#1090).
func TestSetPassOnePathWrapper(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	c := runner.Config{MutationTimeout: time.Minute}
	c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")
	l := resolving{fingerprinted: fingerprinted{}}
	tool := funcsRun{runs: filepath.Join(t.TempDir(), "runs")}

	if _, problem := Set(l, tool, c, parseStatus("e"), root, ".", nil, []string{"A"}); problem != "" {
		t.Fatal(problem)
	}

	lines := preambleRunLines(t, c.Metrics)
	if len(lines) != 1 || lines[0]["path"] != "wrapper" {
		t.Errorf("pass 1 run path = %v; want wrapper", lines[0]["path"])
	}
}
