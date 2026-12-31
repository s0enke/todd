package mutation

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// streaming is scripted with stream events on its stdout.
type streaming struct{ scripted }

func (streaming) StreamsEvents() {}

// streamLines are the lines of the metrics file path with the message msg.
func streamLines(t *testing.T, path, msg string) []map[string]any {
	t.Helper()
	b, _ := os.ReadFile(path)
	var got []map[string]any
	for d := json.NewDecoder(bytes.NewReader(b)); d.More(); {
		var rec map[string]any
		if err := d.Decode(&rec); err != nil {
			t.Fatal(err)
		}
		if rec["msg"] == msg {
			got = append(got, rec)
		}
	}
	return got
}

// A progress event is logged when it arrives (#1807): the run here ends only
// once its first event is in the metrics file. The line has the package and
// the fields of the event, and the report still comes from its file.
func TestReportLogsAProgressEventWhileTheRunGoes(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, toolRoot)
	metrics := filepath.Join(t.TempDir(), "metrics.jsonl")
	c := runner.Config{MutationTimeout: 10 * time.Second, Exec: runner.Exec{Metrics: metrics, KillGrace: time.Millisecond}}
	script := `echo '{"progress":{"event":"start","mutants":3}}'
until grep -q 'pass 1 progress' '` + metrics + `'; do sleep 0.01; done
echo '{"progress":{"event":"progress","done":2,"buildMs":40}}'
printf done > report`

	b, problem := Report(git.Adapter{}, toy.Toy{}, streaming{scripted{script: script}}, c, root, "calc", nil, nil)

	got := streamLines(t, metrics, "pass 1 progress")
	if string(b) != "done" || problem != "" || len(got) != 2 || got[0]["event"] != "start" || got[0]["mutants"] != 3.0 || got[0]["package"] != "calc" || got[1]["done"] != 2.0 || got[1]["buildMs"] != 40.0 {
		t.Errorf("report %q, problem %q, progress lines %v; want the report and the two events", b, problem, got)
	}
	if skipped := streamLines(t, metrics, "pass 1 skipped lines"); skipped != nil {
		t.Errorf("skipped %v, want no such line", skipped)
	}
}

// A stdout line that is no stream event is skipped and counted (#1807), and
// the events after it are read. The torn tail of a run is no line.
func TestReportCountsTheLinesThatAreNoStreamEvent(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		out     string
		skipped any // the count in the log; nil: no line
	}{
		"of another origin":     {"go: downloading example.com/a v1.0.0\n", 1.0},
		"not whole JSON":        {`{"progress":{"event":"torn"` + "\n", 1.0},
		"an unknown kind":       {`{"other":{"event":"x"}}` + "\n", 1.0},
		"two kinds":             {`{"progress":{"event":"x"},"report":{}}` + "\n", 1.0},
		"two kinds, no record":  {`{"verdict":{},"report":{}}` + "\n", 1.0},
		"progress is no record": {`{"progress":3}` + "\n" + `{"progress":null}` + "\n", 2.0},
		"the other two kinds":   {`{"verdict":{}}` + "\n" + `{"report":{}}` + "\n", nil},
		"nothing else":          {"", nil},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			root := fixture.Committed(t, toolRoot)
			metrics := filepath.Join(t.TempDir(), "metrics.jsonl")
			cfg := runner.Config{MutationTimeout: time.Minute, Exec: runner.Exec{Metrics: metrics}}
			script := `printf '%s' '` + c.out + `'
echo '{"progress":{"event":"last"}}'
printf '{"progress":{"event":"tail"}}'
printf done > report`

			_, problem := Report(git.Adapter{}, toy.Toy{}, streaming{scripted{script: script}}, cfg, root, "calc", nil, nil)

			got := streamLines(t, metrics, "pass 1 progress")
			if problem != "" || len(got) != 1 || got[0]["event"] != "last" {
				t.Errorf("problem %q, progress lines %v; want the last event only", problem, got)
			}
			skipped := streamLines(t, metrics, "pass 1 skipped lines")
			if c.skipped == nil && skipped != nil || c.skipped != nil && (len(skipped) != 1 || skipped[0]["lines"] != c.skipped || skipped[0]["package"] != "calc") {
				t.Errorf("skipped %v, want a count of %v", skipped, c.skipped)
			}
		})
	}
}
