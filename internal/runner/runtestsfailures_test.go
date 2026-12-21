package runner

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
)

// failingRun is an adapter whose test command prints one line, read as
// one failed unit.
type failingRun struct{ lang.Language }

func (failingRun) TestCommand(time.Duration) []string { return []string{"echo", "x"} }

func (failingRun) Parse([]byte) (lang.Result, string) { return lang.Red, "" }

func (failingRun) FailedOutput(stdout []byte) []lang.Failure {
	return []lang.Failure{{Package: "p", Test: "T", Lines: []string{string(stdout)}}}
}

// Each test run logs what its failed units printed (#802).
func TestRunTestsLogsItsFailures(t *testing.T) {
	log := filepath.Join(t.TempDir(), "log.jsonl")

	_, _, _, _ = RunTests(failingRun{}, Config{Exec: Exec{Log: log}}, t.TempDir(), nil)

	var got []any
	for _, r := range toytest.Records(t, log) {
		if r["msg"] == "failing test" {
			got = append(got, r["output"])
		}
	}
	if len(got) != 1 || got[0] != "x\n" {
		t.Errorf("failing test output %q, want the run's stdout once", got)
	}
}
