package mutation

import (
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// TestPassOneMetricsLines through SetBy (#1362): pass one emits an event per
// run, an event per mutant of a run's report and an event per rerun alone
// (#754); a listing of the mutants emits no mutant events.
func TestSetByPassOneMetricsLines(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, toolRoot)
	l := metricResolving{resolving{reruns: map[string]string{
		"hang":  "echo 'u hang' > report",
		"slow":  "echo 'e slow' > report",
		"flaky": "echo 'k flaky' > report",
	}, runs: filepath.Join(t.TempDir(), "runs")}}
	c := runner.Config{MutationTimeout: time.Minute}
	var heard domaineventtest.Memory
	c.Events = &heard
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

	var runs []domainevent.PassOneRunPlanned
	for _, run := range eventsOf[domainevent.PassOneRunPlanned](&heard) {
		run.Path = "" // not of this test
		runs = append(runs, run)
	}
	outcomes, reruns := map[string]string{}, map[string]domainevent.MutantRerunAlone{}
	for _, m := range eventsOf[domainevent.MutantMetPassOne](&heard) {
		outcomes[m.ID] = m.Outcome
	}
	for _, m := range eventsOf[domainevent.MutantRerunAlone](&heard) {
		reruns[m.ID] = m
	}
	wantRuns := []domainevent.PassOneRunPlanned{
		{Package: "calc", Shards: 1, Whole: true},
		{Package: "calc", Shards: min(runtime.GOMAXPROCS(0), 2)},
		{Package: "calc", Shards: 1, Whole: true},
	}
	if !slices.Equal(runs, wantRuns) {
		t.Errorf("run events %+v, want %+v", runs, wantRuns)
	}
	wantOutcomes := map[string]string{"k1": "killed", "e1": "survived", "hang": "unconfirmed", "slow": "unconfirmed", "flaky": "unconfirmed", "A": "survived", "B": "survived"}
	if len(outcomes) != len(wantOutcomes) {
		t.Errorf("mutant events %v, want %v (none for the listing)", outcomes, wantOutcomes)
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
