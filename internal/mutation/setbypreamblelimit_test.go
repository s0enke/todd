package mutation

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// TestSetGivesThePreparedLimit through SetBy (#1362): core computes a
// prepared run's limit by Q84's rule of the preamble's timed run, 7 s ->
// 24 s, for each shard and each rerun alone (#1136).
func TestSetByGivesThePreparedLimit(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	var limits []time.Duration
	l := newTiming(t, &limits)
	c := runner.Config{MutationTimeout: time.Minute}

	if _, problem := SetBy(runwire.Broker, git.Adapter{}, l, plainSelection(funcsRun{runs: filepath.Join(t.TempDir(), "runs")}, c, root), c, parseStatus("e"), root, ".", nil, []string{"A", "U"}); problem != "" {
		t.Fatal(problem)
	}

	if len(limits) < 2 {
		t.Fatalf("planned runs %v; want a shard's and U's rerun", limits)
	}
	for _, got := range limits {
		if got != 24*time.Second {
			t.Errorf("planned limits %v; want 24s each", limits)
			break
		}
	}
}

// TestSetLogsPreambleTimedAndOwn through SetBy (#1362): the pass 1 run
// line names the preamble's timed run and its own time (#1075).
func TestSetByLogsPreambleTimedAndOwn(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	argvs, log := filepath.Join(dir, "argvs"), filepath.Join(dir, "log")
	l := timesApartPreparing{preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}, log, "echo 7 > pre"}}
	c := runner.Config{MutationTimeout: time.Minute}
	c.Metrics = filepath.Join(dir, "metrics.jsonl")

	if _, problem := SetBy(runwire.Broker, git.Adapter{}, l, plainSelection(funcsRun{runs: filepath.Join(dir, "runs")}, c, root), c, parseStatus("e"), root, ".", nil, []string{"A"}); problem != "" {
		t.Fatal(problem)
	}

	lines := preambleRunLines(t, c.Metrics)
	if len(lines) == 0 || lines[0]["preamble timed ms"] != 7.0 || lines[0]["preamble own ms"] != 50.0 {
		t.Errorf("pass 1 run lines %v; want preamble timed ms 7 and preamble own ms 50", lines)
	}
}

// TestSetRunsWithTheFilesGiven through SetBy (#1362): the run sees the
// files it is given in place (#980).
func TestSetByRunsWithTheFilesGiven(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, toolRoot)
	c := runner.Config{MutationTimeout: time.Minute}

	survived, problem := SetBy(runwire.Broker, git.Adapter{}, fingerprinted{}, plainSelection(fileRun{}, c, root), c, escaped, root, ".", map[string]string{"edited.txt": "E1"}, nil)

	if got := setIDs(survived); problem != "" || len(got) != 1 || got[0] != "E1" {
		t.Errorf("survived %q, problem %q; want E1, the edited file's", got, problem)
	}
}
