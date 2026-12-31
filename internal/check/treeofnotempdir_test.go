package check

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// writesNowhere is a port that must not be asked to write a tree.
type writesNowhere struct {
	vcstest.Memory
	t *testing.T
}

func (w writesNowhere) ReadTree(_, tree, dir string) (string, error) {
	w.t.Errorf("ReadTree(%s) into %q, want no call", tree, dir)
	return dir, nil
}

// Without a temp dir there is no place for the tree's files: a todd-error,
// and git writes them nowhere (#978).
func TestCheckTreeOfWithoutATempDir(t *testing.T) {
	project, revs := vcstest.State{Tracked: []string{"a.toy"}}.Memory(t, "/repo")
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "none"))

	got := CheckTreeOf(runwire.Broker, runwire.Kept, writesNowhere{project, t}, toy.Toy{}, runner.Config{}, "/repo", revs.Head, revs.Head)

	if got.Cause != "todd-error" {
		t.Errorf("got %s %q (%s), want todd-error", got.Verdict, got.Cause, got.Reason)
	}
}
