package mutation

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// hanging is a mutation run that does not end by itself.
type hanging struct{ lang.Language }

func (hanging) Mutation(string, []string) ([]string, string) {
	return []string{"sleep", "30"}, "report"
}

// A mutation run that times out names the limit that stopped it (#1742):
// TODD_DEADLINE when the check's deadline comes before the run's own limit,
// else TODD_MUTATION_TIMEOUT.
func TestReportNamesTheLimitThatStoppedTheRun(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
	for _, tc := range []struct {
		name string
		left time.Duration // to the check's deadline
		want string
	}{
		{"the check's deadline", time.Minute, "the mutation run was stopped at the check's deadline, TODD_DEADLINE (9m0s)"},
		{"its own limit", time.Hour, "the mutation run took longer than TODD_MUTATION_TIMEOUT (4m0s)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := runner.Config{MutationTimeout: 4 * time.Minute, Deadline: 9 * time.Minute}
			c.Until = time.Now().Add(tc.left)
			c.After = func(time.Duration) <-chan time.Time { return time.After(0) } // the limit is over at once

			_, problem := Report(git.Adapter{}, toy.Toy{}, hanging{}, c, root, ".", nil, nil)

			if problem != tc.want {
				t.Errorf("problem %q, want %q", problem, tc.want)
			}
		})
	}
}
