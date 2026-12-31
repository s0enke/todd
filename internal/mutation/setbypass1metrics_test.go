package mutation

import (
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// TestPassOneMetricsLines through SetBy (#1362): pass one logs a line per
// run, a line per mutant of a run's report and a line per rerun alone
// (#754); a listing of the mutants logs no mutant lines.
func TestSetByPassOneMetricsLines(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, toolRoot)
	l := metricResolving{resolving{reruns: map[string]string{
		"hang":  "echo 'u hang' > report",
		"slow":  "echo 'e slow' > report",
		"flaky": "echo 'k flaky' > report",
	}, runs: filepath.Join(t.TempDir(), "runs")}}
	c := runner.Config{MutationTimeout: time.Minute}
	c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")
	tool := resolveRun{script: "printf 'k k1\\ne e1\\nu hang\\nu slow\\nu flaky\\n' > report"}

	if _, problem := SetBy(runwire.Broker, git.Adapter{}, l, plainSelection(tool, c, root), c, parseStatus("e"), root, "calc", nil, nil); problem != "" {
		t.Fatal(problem)
	}
	if _, problem := SetBy(runwire.Broker, git.Adapter{}, l, plainSelection(funcsRun{runs: filepath.Join(t.TempDir(), "runs")}, c, root), c, parseStatus("e"), root, "calc", nil, []string{"A", "B"}); problem != "" {
		t.Fatal(problem)
	}
	if _, problem := List(git.Adapter{}, l, c, root, nil, "calc", nil); problem != "" {
		t.Fatal(problem)
	}

	runs, outcomes, reruns := []pass1Line{}, map[string]string{}, map[string]pass1Line{}
	for _, line := range pass1Lines(t, c.Metrics) {
		switch line.Msg {
		case "pass 1 run":
			runs = append(runs, line)
		case "pass 1 mutant":
			outcomes[line.ID] = line.Outcome
		case "pass 1 rerun":
			reruns[line.ID] = line
		}
	}
	wantRuns := []pass1Line{
		{Msg: "pass 1 run", Package: "calc", Shards: 1, Whole: true},
		{Msg: "pass 1 run", Package: "calc", Shards: min(runtime.GOMAXPROCS(0), 2)},
		{Msg: "pass 1 run", Package: "calc", Shards: 1, Whole: true},
	}
	if len(runs) != len(wantRuns) || runs[0] != wantRuns[0] || runs[1] != wantRuns[1] || runs[2] != wantRuns[2] {
		t.Errorf("run lines %+v, want %+v", runs, wantRuns)
	}
	wantOutcomes := map[string]string{"k1": "killed", "e1": "survived", "hang": "unconfirmed", "slow": "unconfirmed", "flaky": "unconfirmed", "A": "survived", "B": "survived"}
	if len(outcomes) != len(wantOutcomes) {
		t.Errorf("mutant lines %v, want %v (none for the listing)", outcomes, wantOutcomes)
	}
	for id, want := range wantOutcomes {
		if outcomes[id] != want {
			t.Errorf("mutant %s: outcome %q, want %q", id, outcomes[id], want)
		}
	}
	for id, want := range map[string][2]bool{"hang": {true, true}, "slow": {false, false}, "flaky": {true, false}} {
		if r := reruns[id]; r.Detected != want[0] || r.TimedOut != want[1] {
			t.Errorf("rerun of %s: detected %v, timed out %v; want %v, %v", id, r.Detected, r.TimedOut, want[0], want[1])
		}
	}
}
