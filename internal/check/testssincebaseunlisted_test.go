package check

import (
	"errors"
	"testing"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/vcs"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// noChanged cannot list what changed, as a git whose diff fails.
type noChanged struct{ vcs.VCS }

func (noChanged) Changed(string, string) ([]string, error) {
	return nil, errors.New("fatal: a lock")
}

// Changed tests that git cannot list are a problem (#562, roborev 466): the
// ones not listed would go unjudged. The base copy no longer asks for the
// list (#1963).
func TestTestsSinceBaseWithoutTheList(t *testing.T) {
	root := t.TempDir()
	project, _ := vcstest.State{}.Memory(t, root)

	got := testsSinceBase(runwire.Broker, runwire.Kept, noChanged{project}, toy.Toy{}, runner.Config{Base: "HEAD"}, root)

	if want := judge.Denied("todd-error", "git could not list the changes since the base (fatal: a lock): run the same step again; if it ends here again, fix what git names"); got.Verdict != want.Verdict || got.Cause != want.Cause || got.Reason != want.Reason {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
