package result

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runwire"
)

// A production edit on a red tree whose build fails ends at the dirty run
// when stop, given the dirty run's state, says so (#1132): no affected run
// follows. Otherwise, and on a build that doesn't fail, the affected tests
// run as with State.
func TestStateUnless(t *testing.T) {
	unbuilt := lang.UnitID{".", ""}
	for _, c := range []struct {
		name        string
		dirty, edit string
		stop, asked bool
		result      lang.Result
		cause       string
		runs        []string
	}{
		{"failed build, stopped", toyBroken, toyBroke, true, true, lang.Amber, "compile-error", []string{"dirty"}},
		{"failed build, not stopped", toyBroken, toyBroke, false, true, lang.Amber, "compile-error", []string{"dirty", "all"}},
		{"red dirty tests", toyRed, toySub, true, false, lang.Red, "", []string{"dirty", "deps", "map", "all"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			root, log := toyProject(t)
			var given *judge.State

			s, problem := StateUnless(runwire.Kept, git.Adapter{}, toyCanned{dirty: c.dirty, all: toyRed, log: log}, config(), root, map[string]string{"calc.toy": c.edit}, func(s judge.State) bool {
				given = &s
				return c.stop
			})

			if got := runs(t, log); problem != "" || s.Result != c.result || s.Cause != c.cause || (given != nil) != c.asked || !slices.Equal(got, c.runs) {
				t.Errorf("got %v %q %q, asked %v, runs %v; want %v %q, asked %v, runs %v", s.Result, s.Cause, problem, given != nil, got, c.result, c.cause, c.asked, c.runs)
			}
			if given == nil {
				return
			}
			if passed, ok := given.Units[unbuilt]; given.Result != lang.Amber || given.Cause != "compile-error" || !ok || passed {
				t.Errorf("stop given %+v; want the dirty run's amber compile-error, with the package unbuilt", *given)
			}
		})
	}
}
