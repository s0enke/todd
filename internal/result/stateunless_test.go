package result

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/judge"
)

// A production edit on a red tree whose build fails ends at the dirty run
// when stop says so (#1132): no affected run follows. Otherwise, and on a
// build that doesn't fail, the affected tests run as with State.
func TestStateUnless(t *testing.T) {
	for _, c := range []struct {
		name        string
		dirty, edit string
		stop, asked bool
		runs        []string
	}{
		{"failed build, stopped", toyBroken, toyBroke, true, true, []string{"dirty"}},
		{"failed build, not stopped", toyBroken, toyBroke, false, true, []string{"dirty", "all"}},
		{"red dirty tests", toyRed, toySub, true, false, []string{"dirty", "map", "all"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			root, log := toyProject(t)
			asked := false

			s, problem := StateUnless(toyCanned{dirty: c.dirty, all: toyRed, log: log}, config(), root, map[string]string{"calc.toy": c.edit}, func(s judge.State) bool {
				asked = true
				return c.stop
			})

			if got := runs(t, log); problem != "" || asked != c.asked || !slices.Equal(got, c.runs) {
				t.Errorf("got %v %q, asked %v, runs %v; want asked %v, runs %v", s.Result, problem, asked, got, c.asked, c.runs)
			}
		})
	}
}
