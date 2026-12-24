package mutation

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/runner"
)

// The pass 1 run line of a helper run says one shard, whether it was stored,
// and whether it is of the whole package (#1090). The functions in another
// order are the same run, so its report is stored (#347).
func TestSetByHelperRunLines(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, filepath.Join(dir, "argvs")}, filepath.Join(dir, "log"), "echo 7 > pre"}
	l := preparingPassOne{base, resolveRun{script: "printf 'e e1\\nk k1\\n' > report"}}
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, PassOne: true, Cache: t.TempDir(), Exec: runner.Exec{Metrics: filepath.Join(dir, "metrics.jsonl")}}
	c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}

	for _, funcs := range [][]string{nil, {"A", "B"}, {"B", "A"}} {
		if _, problem := setByAnswering(l, plainSelection(l, c, root), c, parseStatus("e"), root, ".", nil, funcs); problem != "" {
			t.Fatal(problem)
		}
	}

	lines := preambleRunLines(t, c.Metrics)
	if len(lines) != 3 {
		t.Fatalf("pass 1 run lines %v; want three", lines)
	}
	for i, want := range []struct {
		stored float64
		whole  bool
		path   string
	}{{0, true, "helper"}, {0, false, "helper"}, {1, false, "wrapper"}} {
		if got := lines[i]; got["shards"] != 1.0 || got["stored"] != want.stored || got["whole"] != want.whole || got["path"] != want.path {
			t.Errorf("pass 1 run line %d: %v; want one shard and %+v", i, got, want)
		}
	}
}
