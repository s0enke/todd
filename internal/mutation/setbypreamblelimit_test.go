package mutation

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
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

// TestSetLogsPreambleTimedAndOwn through SetBy (#1362): the planned run
// names the preamble's timed run and its own time (#1075).
func TestSetByLogsPreambleTimedAndOwn(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	argvs, log := filepath.Join(dir, "argvs"), filepath.Join(dir, "log")
	l := timesApartPreparing{preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}, log, "echo 7 > pre"}}
	c := runner.Config{MutationTimeout: time.Minute}
	var heard domaineventtest.Memory
	c.Events = &heard

	if _, problem := SetBy(runwire.Broker, git.Adapter{}, l, plainSelection(funcsRun{runs: filepath.Join(dir, "runs")}, c, root), c, parseStatus("e"), root, ".", nil, []string{"A"}); problem != "" {
		t.Fatal(problem)
	}

	runs := plannedRuns(t, &heard)
	if len(runs) == 0 || runs[0].Preamble == nil || *runs[0].Preamble != (domainevent.PreambleTimes{Timed: 7 * time.Millisecond, Own: 50 * time.Millisecond}) {
		t.Errorf("planned runs %+v; want a preamble with Timed 7ms and Own 50ms", runs)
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
