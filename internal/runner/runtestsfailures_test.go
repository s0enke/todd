package runner

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/lang"
)

// failingRun is an adapter whose test command prints one line, read as
// one failed unit.
type failingRun struct{ lang.Language }

func (failingRun) TestCommand(time.Duration) []string { return []string{"echo", "x"} }

func (failingRun) Parse([]byte) (lang.Result, string) { return lang.Red, "" }

func (failingRun) FailedOutput(stdout []byte) []lang.Failure {
	return []lang.Failure{{Package: "p", Test: "T", Lines: []string{string(stdout)}}}
}

// Each test run tells what its failed units printed (#802).
func TestRunTestsLogsItsFailures(t *testing.T) {
	var heard domaineventtest.Memory

	_, _, _, _ = RunTests(failingRun{}, Config{Exec: Exec{Events: &heard}}, t.TempDir(), nil)

	got := eventsOf[domainevent.TestFailed](&heard)
	if len(got) != 1 || got[0].Output != "x\n" {
		t.Errorf("failed tests %+v, want the run's stdout once", got)
	}
}
