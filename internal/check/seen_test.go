package check

import (
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/start"
	"github.com/s0enke/todd/internal/vcs"
)

// markSeen makes the code on disk under root the seen tree, as a check of it
// with vcs does: with a record, the next check makes no start (#1700).
func markSeen(t *testing.T, vcs vcs.VCS, l lang.Language, root string) {
	t.Helper()
	c := runner.LoadConfig()
	c.Read = base.DiskFiles(vcs, l, root)
	start.After(vcs, l, c, root, "", "", false)
}

// makeStart makes the start of the code on disk under root, as a check with
// vcs does, so that the next check makes none (#1700).
func makeStart(t *testing.T, vcs vcs.VCS, l lang.Language, root string) {
	t.Helper()
	if _, started, problem := start.Before(runwire.Broker, runwire.Kept, vcs, l, runner.LoadConfig(), root); !started || problem != "" {
		t.Fatalf("started %v (%s), want a start", started, problem)
	}
}
