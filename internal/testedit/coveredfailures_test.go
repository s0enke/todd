package testedit

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// failedCoverage is coverageRun whose run reads as one failed unit that
// printed the run's stdout.
type failedCoverage struct{ coverageRun }

func (failedCoverage) FailedOutput(stdout []byte) []lang.Failure {
	return []lang.Failure{{Package: ".", Test: "test_add", Lines: []string{string(stdout)}}}
}

// The coverage run of the old tests logs what its failed units printed
// (#802): its failure is a problem, which denies the edit.
func TestCoveredLogsTheRunsFailures(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), addTest)
	c := runner.ConfigFrom(nil)
	c.TestTimeout = 10 * time.Second
	c.Log = filepath.Join(t.TempDir(), "log.jsonl")

	_, _ = Covered(runwire.Broker, git.Adapter{}, failedCoverage{coverageRun{argv: []string{"sh", "-c", "echo ran; exit 3"}, profile: "cover.out"}}, c, root, ".", "calc_test.toy", reworded)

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
	if len(got) != 1 || got[0] != "ran\n" {
		t.Errorf("failing test outputs %q, want the coverage run's once", got)
	}
}
