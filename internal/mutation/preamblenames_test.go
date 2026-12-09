package mutation

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/runner"
)

// timesApartPreparing is a preparing toy whose preamble's tests' timed run
// and own time differ.
type timesApartPreparing struct{ preparing }

func (timesApartPreparing) Times([]byte) (time.Duration, time.Duration, error) {
	return 7 * time.Millisecond, 50 * time.Millisecond, nil
}

// The pass 1 run line names the preamble's two times by what they are
// (#1075): its tests' timed run, Q84's base, and its own time, build and
// self-check included.
func TestSetLogsPreambleTimedAndOwn(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	argvs, log := filepath.Join(dir, "argvs"), filepath.Join(dir, "log")
	l := timesApartPreparing{preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}, log, "echo 7 > pre"}}
	c := runner.Config{MutationTimeout: time.Minute}
	c.Metrics = filepath.Join(dir, "metrics.jsonl")

	if _, problem := Set(l, funcsRun{runs: filepath.Join(dir, "runs")}, c, parseStatus("e"), root, ".", nil, []string{"A"}); problem != "" {
		t.Fatal(problem)
	}

	lines := preambleRunLines(t, c.Metrics)
	if len(lines) == 0 || lines[0]["preamble timed ms"] != 7.0 || lines[0]["preamble own ms"] != 50.0 {
		t.Errorf("pass 1 run lines %v; want preamble timed ms 7 and preamble own ms 50", lines)
	}
}
