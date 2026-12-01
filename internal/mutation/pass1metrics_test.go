package mutation

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// metricResolving is a resolving toy that also reads its report's killed
// (k) and escaped (e) mutants, and lists the mutant L1 as killed.
type metricResolving struct{ resolving }

func (metricResolving) ParseMutation(b []byte) ([]lang.Mutant, error) {
	return parseStatus("k")(b)
}

func (metricResolving) ParseSurvivors(b []byte) ([]lang.Mutant, error) {
	return parseStatus("e")(b)
}

func (metricResolving) MutantList(string, []string) ([]string, string) {
	return []string{"sh", "-c", "printf 'k L1\\n' > report"}, "report"
}

// pass1Line is a pass-one metrics line.
type pass1Line struct {
	Msg, Package, ID, Outcome string
	Shards, Stored            int
	Whole, Detected           bool
	TimedOut                  bool `json:"timed out"`
}

func pass1Lines(t *testing.T, path string) []pass1Line {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var out []pass1Line
	for d := json.NewDecoder(bytes.NewReader(b)); d.More(); {
		var l pass1Line
		if err := d.Decode(&l); err != nil {
			t.Fatal(err)
		}
		out = append(out, l)
	}
	return out
}

// Pass one logs a line per run: its package, how many shards and how many
// came from the store, and whether it is the whole package; a line per
// mutant of a run's report: killed, survived or unconfirmed; and a line per
// rerun alone: detected, and whether it timed out again (#754). A listing
// of the mutants logs no mutant lines: no test ran.
func TestPassOneMetricsLines(t *testing.T) {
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

	if _, problem := Set(l, tool, c, parseStatus("e"), root, "calc", nil, nil); problem != "" {
		t.Fatal(problem)
	}
	if _, problem := Set(l, funcsRun{runs: filepath.Join(t.TempDir(), "runs")}, c, parseStatus("e"), root, "calc", nil, []string{"A", "B"}); problem != "" {
		t.Fatal(problem)
	}
	if _, problem := List(l, c, root, nil, "calc", nil); problem != "" {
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
