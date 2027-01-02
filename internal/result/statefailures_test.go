package result

import (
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

// The dirty run of a tree tells what its failed units printed (#802).
func TestStateLogsTheDirtyRunsFailures(t *testing.T) {
	root, log := toyProject(t)
	c := config()
	heard := hear(&c)

	_, _ = State(runwire.Kept, git.Adapter{}, failedDirty{toyCanned{dirty: toyRed, all: toyGreen, log: log}}, c, root, map[string]string{"calc.toy": toySub}, false)

	if got := failedOutputs(heard); len(got) != 1 || got[0] != toyRed {
		t.Errorf("failing test outputs %q, want the dirty run's %q once", got, toyRed)
	}
}
