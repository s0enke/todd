package check

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A check that makes a start and then ends at its deadline says both: the
// next check of the same edit makes no start, so no later answer names it
// (Q159). The added test sleeps past the deadline; the start runs only the
// fast one.
func TestDeadlineDenyNamesTheStart(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir on macOS
	fast := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": toyTreeAdd("$1 + $2"), "calc_test.toy": fast})
	c := runner.ConfigFrom([]string{"TODD_DEADLINE=5s"})
	c.KillGrace = 100 * time.Millisecond

	v := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc_test.toy", fast+"test_slow() {\n\tsleep 60\n}\n")

	want := judge.Denied("todd-error", "the check took longer than TODD_DEADLINE (5s): try the edit again, finished runs are kept; if it ends here again, tell the maintainer").WithStart("green")
	if v.Verdict != want.Verdict || v.Cause != want.Cause || v.Reason != want.Reason || v.Start != want.Start {
		t.Errorf("got %+v, want %+v", v, want)
	}
}
