package mutation

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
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
		var heard domaineventtest.Memory
		c := runner.Config{MutationTimeout: time.Minute, PassOne: passOne, Exec: runner.Exec{Events: &heard}}

		if _, problem := List(git.Adapter{}, l, c, root, nil, ".", []string{"A", "B"}); problem != "" {
			t.Fatal(problem)
		}

		if runs := plannedRuns(t, &heard); len(runs) != 1 || runs[0].Shards != 1 {
			t.Errorf("pass one %v: planned runs %+v; want one with 1 shard", passOne, runs)
		}
	}
}
