package refactor

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// failedNamed is toyScripted whose named run reads as one failed unit that
// printed the run's stdout.
type failedNamed struct{ toyScripted }

func (failedNamed) FailedOutput(stdout []byte) []lang.Failure {
	return []lang.Failure{{Package: ".", Test: "test_add", Lines: []string{string(stdout)}}}
}

// The refactor check's run of the named tests logs what its failed units
// printed (#802).
func TestNamedResultLogsItsFailures(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests})
	c := runner.LoadConfig()
	c.Log = filepath.Join(t.TempDir(), "log.jsonl")

	_, _, _ = namedResult(toddignore.VCS, failedNamed{toyScripted{named: toyRed, log: filepath.Join(t.TempDir(), "runs")}}, c, root, []string{"test_add"})

	b, err := os.ReadFile(c.Log)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	var got []string
	for d := json.NewDecoder(bytes.NewReader(b)); d.More(); {
		var r struct{ Msg, Output string }
		if err := d.Decode(&r); err != nil {
			t.Fatal(err)
		}
		if r.Msg == "failing test" {
			got = append(got, r.Output)
		}
	}
	if len(got) != 1 || got[0] != toyRed {
		t.Errorf("failing test outputs %q, want the named run's %q once", got, toyRed)
	}
}
