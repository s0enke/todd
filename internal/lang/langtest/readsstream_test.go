package langtest

import (
	"errors"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// streamed is helped whose helper sends stream events on its stdout, as Go's
// does.
type streamed struct{ helped }

func (s streamed) PassOneFor(run lang.PassOneRun) lang.Language {
	return streamedRun{helperRun{s.helped, run}}
}

type streamedRun struct{ helperRun }

func (streamedRun) StreamsEvents() {}

func (streamedRun) Mutation(string, []string) ([]string, string) {
	return []string{"printf", `{"verdict":{"ID":"a"}}\n{"report":{"killed":["a"]}}\n`}, ""
}

// The report of a helper that sends stream events is the one of its report
// line, the last one (#1812).
func TestReadsReportOfAStream(t *testing.T) {
	b, _, err := readsReport(streamed{helped{list: []string{"true"}}}, runner.Exec{}, t.TempDir(), "p")

	if want := `{"killed":["a"]}`; string(b) != want || err != nil {
		t.Errorf("report %q (%v), want %q", b, err, want)
	}
}

// streamFails is streamed whose helper fails.
type streamFails struct{ streamed }

func (s streamFails) PassOneFor(run lang.PassOneRun) lang.Language {
	return streamFailsRun{s.streamed.PassOneFor(run).(streamedRun)}
}

type streamFailsRun struct{ streamedRun }

func (streamFailsRun) Mutation(string, []string) ([]string, string) {
	return []string{"sh", "-c", "exit 3"}, ""
}

// A helper that fails gives its exit code as the error (#1812), and not that
// its stdout has no report line.
func TestReadsReportOfAStreamThatFails(t *testing.T) {
	_, _, err := readsReport(streamFails{streamed{helped{list: []string{"true"}}}}, runner.Exec{}, t.TempDir(), "p")

	var failed runner.ErrTestCommand
	if !errors.As(err, &failed) || failed.Exit != 3 {
		t.Errorf("error %v, want a failed run with exit 3", err)
	}
}
