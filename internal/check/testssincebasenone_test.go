package check

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A change with no test file in it is green before any copy of the base:
// a project that cannot be copied is then no problem.
func TestTestsSinceBaseWithNoTestChangedMakesNoBaseCopy(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": "a\n"})
	c := runner.LoadConfig()
	c.Base = "HEAD"
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "gone")) // git lists the changes, the copy fails

	got := testsSinceBase(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root)

	if got.Verdict != "allow" || got.Cause != "green" {
		t.Errorf("got %s %q (%s), want allow green", got.Verdict, got.Cause, got.Reason)
	}
}
