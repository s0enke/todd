package testedit

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// hangingCoverage is toy whose coverage run does not end by itself.
type hangingCoverage struct{ toy.Toy }

func (hangingCoverage) Coverage(string, []string) ([]string, string) {
	return []string{"sleep", "30"}, "cover.out"
}

// A coverage run that times out names the limit that stopped it (#1829):
// TODD_DEADLINE when the check's deadline comes before the run's own limit,
// else TODD_TEST_TIMEOUT.
func TestCoveredNamesTheLimitThatStoppedTheRun(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc_test.toy": addTest})
	for _, tc := range []struct {
		name string
		left time.Duration // to the check's deadline
		want string
	}{
		{"the check's deadline", time.Minute, "the coverage run was stopped at the check's deadline, TODD_DEADLINE (9m0s)"},
		{"its own limit", time.Hour, "the coverage run took longer than TODD_TEST_TIMEOUT (4m0s)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := runner.Config{TestTimeout: 4 * time.Minute, Deadline: 9 * time.Minute}
			c.Until = time.Now().Add(tc.left)
			c.After = func(time.Duration) <-chan time.Time { return time.After(0) } // the limit is over at once

			_, problem := Covered(runwire.Broker, git.Adapter{}, hangingCoverage{}, c, root, ".", "calc_test.toy", reworded)

			if problem != tc.want {
				t.Errorf("problem %q, want %q", problem, tc.want)
			}
		})
	}
}
