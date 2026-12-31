package check

import (
	"errors"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// listsNothing is a port that cannot list the changes, and that must not be
// asked for the ignored files.
type listsNothing struct {
	vcstest.Memory
	t *testing.T
}

func (listsNothing) ChangedIn(_, _, _, _ string) ([]string, error) {
	return nil, errors.New("fatal: a lock")
}

func (l listsNothing) Ignored(root string) ([]string, error) {
	l.t.Errorf("Ignored(%s), want no call", root)
	return nil, nil
}

// A checkpoint of a tree whose changes git cannot list ends there: it copies
// no ignored files and runs no test (#2161).
func TestCheckTreeOfWithoutTheListEndsThere(t *testing.T) {
	root := t.TempDir()
	project, revs := vcstest.State{Tracked: []string{"a.toy"}}.Memory(t, root)

	got := CheckTreeOf(runwire.Broker, runwire.Kept, listsNothing{project, t}, toy.Toy{}, runner.Config{}, root, revs.Head, revs.Head)

	if got.Cause != "todd-error" || !strings.Contains(got.Reason, "fatal: a lock") {
		t.Errorf("got %s %q (%s), want todd-error with git's message", got.Verdict, got.Cause, got.Reason)
	}
}
