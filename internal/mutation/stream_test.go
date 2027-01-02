package mutation

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// streaming is scripted with stream events on its stdout.
type streaming struct{ scripted }

func (streaming) StreamsEvents() {}

// signalling is a Memory that writes the file arrived when it hears a
// PassOneProgressed event, so that a script can wait for the event.
type signalling struct {
	domaineventtest.Memory
	arrived string
}

func (s *signalling) Hear(of domainevent.Origin, e domainevent.Event) {
	s.Memory.Hear(of, e)
	if _, ok := e.(domainevent.PassOneProgressed); ok {
		_ = os.WriteFile(s.arrived, nil, 0o600) // without the file, the run is cut and the test fails
	}
}

// A progress event is emitted when it arrives (#1807): the run here ends only
// once its first event is heard. The event has the package and the fields of
// the stream event, and the report still comes from its file.
func TestReportLogsAProgressEventWhileTheRunGoes(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, toolRoot)
	heard := signalling{arrived: filepath.Join(t.TempDir(), "arrived")}
	c := runner.Config{MutationTimeout: time.Minute, Exec: runner.Exec{Events: &heard, KillGrace: time.Millisecond}}
	script := `echo '{"progress":{"event":"start","mutants":3}}'
until [ -e '` + heard.arrived + `' ]; do sleep 0.01; done
echo '{"progress":{"event":"progress","done":2,"buildMs":40}}'
printf done > report`

	b, problem := Report(git.Adapter{}, toy.Toy{}, streaming{scripted{script: script}}, c, root, "calc", nil, nil)

	got := eventsOf[domainevent.PassOneProgressed](&heard.Memory)
	if string(b) != "done" || problem != "" || len(got) != 2 || got[0].Fields["event"] != "start" || got[0].Fields["mutants"] != 3.0 || got[0].Package != "calc" || got[1].Fields["done"] != 2.0 || got[1].Fields["buildMs"] != 40.0 {
		t.Errorf("report %q, problem %q, progress events %v; want the report and the two events", b, problem, got)
	}
	if skipped := eventsOf[domainevent.StreamLinesSkipped](&heard.Memory); skipped != nil {
		t.Errorf("skipped %v, want no such event", skipped)
	}
}

// A stdout line that is no stream event is skipped and counted (#1807), and
// the events after it are read. The torn tail of a run is no line.
func TestReportCountsTheLinesThatAreNoStreamEvent(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		out     string
		skipped int // the count in the event; 0: no event
	}{
		"of another origin":     {"go: downloading example.com/a v1.0.0\n", 1},
		"not whole JSON":        {`{"progress":{"event":"torn"` + "\n", 1},
		"an unknown kind":       {`{"other":{"event":"x"}}` + "\n", 1},
		"two kinds":             {`{"progress":{"event":"x"},"report":{}}` + "\n", 1},
		"two kinds, no record":  {`{"verdict":{},"report":{}}` + "\n", 1},
		"progress is no record": {`{"progress":3}` + "\n" + `{"progress":null}` + "\n", 2},
		"the other two kinds":   {`{"verdict":{}}` + "\n" + `{"report":{}}` + "\n", 0},
		"nothing else":          {"", 0},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			root := fixture.Committed(t, toolRoot)
			var heard domaineventtest.Memory
			cfg := runner.Config{MutationTimeout: time.Minute, Exec: runner.Exec{Events: &heard}}
			script := `printf '%s' '` + c.out + `'
echo '{"progress":{"event":"last"}}'
printf '{"progress":{"event":"tail"}}'
printf done > report`

			_, problem := Report(git.Adapter{}, toy.Toy{}, streaming{scripted{script: script}}, cfg, root, "calc", nil, nil)

			got := eventsOf[domainevent.PassOneProgressed](&heard)
			if problem != "" || len(got) != 1 || got[0].Fields["event"] != "last" {
				t.Errorf("problem %q, progress events %v; want the last event only", problem, got)
			}
			skipped := eventsOf[domainevent.StreamLinesSkipped](&heard)
			if c.skipped == 0 && skipped != nil || c.skipped != 0 && (len(skipped) != 1 || skipped[0] != domainevent.StreamLinesSkipped{Package: "calc", Lines: c.skipped}) {
				t.Errorf("skipped %v, want a count of %v", skipped, c.skipped)
			}
		})
	}
}
