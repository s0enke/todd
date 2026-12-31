package result

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runwire"
)

// failedDirty is toyCanned whose runs read as one failed unit that printed
// the run's stdout.
type failedDirty struct{ toyCanned }

func (failedDirty) FailedOutput(stdout []byte) []lang.Failure {
	return []lang.Failure{{Package: ".", Test: "test_add", Lines: []string{string(stdout)}}}
}

// failingOutputs are the outputs of the "failing test" lines in the log.
func failingOutputs(t *testing.T, log string) []string {
	t.Helper()
	b, err := os.ReadFile(log)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	var out []string
	for d := json.NewDecoder(bytes.NewReader(b)); d.More(); {
		var r struct{ Msg, Output string }
		if err := d.Decode(&r); err != nil {
			t.Fatal(err)
		}
		if r.Msg == "failing test" {
			out = append(out, r.Output)
		}
	}
	return out
}

// The dirty run of a tree logs what its failed units printed (#802).
func TestStateLogsTheDirtyRunsFailures(t *testing.T) {
	root, log := toyProject(t)
	c := config()
	c.Log = filepath.Join(t.TempDir(), "log.jsonl")

	_, _ = State(runwire.Kept, git.Adapter{}, failedDirty{toyCanned{dirty: toyRed, all: toyGreen, log: log}}, c, root, map[string]string{"calc.toy": toySub}, false)

	if got := failingOutputs(t, c.Log); len(got) != 1 || got[0] != toyRed {
		t.Errorf("failing test outputs %q, want the dirty run's %q once", got, toyRed)
	}
}
