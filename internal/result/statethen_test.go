package result

import (
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/runwire"
	"testing"
)

// StateThen calls then once after a dirty run that is not amber, before the
// later runs, and not after one that is (#621, Q103).
func TestStateThenCallsThenUnlessAmber(t *testing.T) {
	for _, tc := range []struct {
		name, dirty string
		calls       int
	}{
		{"red", toyRed, 1},
		{"green", toyGreen, 1},
		{"amber", toyBroken, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, log := toyProject(t)
			calls := 0

			_, _ = StateThen(runwire.Kept, git.Adapter{}, toyCanned{dirty: tc.dirty, all: toyGreen, log: log}, config(), root, map[string]string{"calc.toy": toySub}, false, func() { calls++ })

			if calls != tc.calls {
				t.Errorf("then called %d times, want %d", calls, tc.calls)
			}
		})
	}
}
