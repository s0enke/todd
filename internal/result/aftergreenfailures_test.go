package result

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/git"
)

// The dirty run of a production edit on a green tree logs what its failed
// units printed (#802).
func TestAfterGreenLogsTheDirtyRunsFailures(t *testing.T) {
	root, log := toyProject(t)
	c := config()
	c.Log = filepath.Join(t.TempDir(), "log.jsonl")

	_, _ = AfterGreen(base.Kept, git.Adapter{}, failedDirty{toyCanned{dirty: toyRed, log: log}}, c, root, map[string]string{"calc.toy": toySub})

	if got := failingOutputs(t, c.Log); len(got) != 1 || got[0] != toyRed {
		t.Errorf("failing test outputs %q, want the dirty run's %q once", got, toyRed)
	}
}
