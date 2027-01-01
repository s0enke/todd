package mutation

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A preamble that fails is the problem of a package with one run too (#1596).
func TestSetByPreambleOfOneRunFails(t *testing.T) {
	t.Parallel()
	root, dir := fixture.Committed(t, toolRoot), t.TempDir()
	l := preparing{shardResolving{resolving{}, filepath.Join(dir, "argvs")}, filepath.Join(dir, "log"), "exit 3"}
	tool := funcsRun{runs: filepath.Join(dir, "runs")}
	c := runner.Config{MutationTimeout: time.Minute}

	_, problem := SetBy(runwire.Broker, git.Adapter{}, l, plainSelection(tool, c, root), c, parseStatus("e"), root, ".", nil, []string{"A"})

	if want := "the mutation tool failed (exit 3): "; problem != want {
		t.Errorf("problem %q; want %q", problem, want)
	}
}
