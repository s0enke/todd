package mutation

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/runner"
)

// A listing of some functions is one run of the tool (#1791), with the
// pass-one helper on and off: it runs no test, so shards only load the
// package again.
func TestListIsOneRun(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	for _, passOne := range []bool{true, false} {
		dir := t.TempDir()
		base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, filepath.Join(dir, "argvs")}, filepath.Join(dir, "log"), "exit 3"}
		l := preparingPassOne{base, nil}
		c := runner.Config{MutationTimeout: time.Minute, PassOne: passOne, Exec: runner.Exec{Metrics: filepath.Join(dir, "metrics.jsonl")}}

		if _, problem := List(git.Adapter{}, l, c, root, nil, ".", []string{"A", "B"}); problem != "" {
			t.Fatal(problem)
		}

		if lines := preambleRunLines(t, c.Metrics); len(lines) != 1 || lines[0]["shards"] != 1.0 {
			t.Errorf("pass one %v: pass 1 run lines %v; want one with 1 shard", passOne, lines)
		}
	}
}
