package result

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/runwire"
)

// The dirty run of a production edit on a green tree logs what its failed
// units printed (#802), once; the plain run after it logs its own (#1890),
// here nothing, which the fake reads as a failed unit too.
func TestAfterGreenLogsTheDirtyRunsFailures(t *testing.T) {
	root, log := toyProject(t)
	c := config()
	c.Log = filepath.Join(t.TempDir(), "log.jsonl")

	_, _ = AfterGreen(runwire.Kept, git.Adapter{}, failedDirty{toyCanned{dirty: toyRed, log: log}}, c, root, map[string]string{"calc.toy": toySub})

	if got, want := failingOutputs(t, c.Log), []string{toyRed, ""}; !slices.Equal(got, want) {
		t.Errorf("failing test outputs %q, want the dirty run's, then the plain run's: %q", got, want)
	}
}
