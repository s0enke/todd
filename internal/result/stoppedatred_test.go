package result

import (
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// A check that stops at its settled red dirty run says so once (#2362). A
// check on the full path does not: here a red one whose package has to run as
// a whole, a green one, and a red checkpoint.
func TestStateThenSaysThatItStoppedAtRed(t *testing.T) {
	for _, tc := range []struct {
		name, edit string
		checkpoint bool
		want       int
	}{
		{"a new failing test", helpersFile + failingStep, false, 1},
		{"a changed helper too", "two() {\n\techo 4\n}\ntest_two() {\n\t[ \"$(two)\" = 2 ]\n}\n" + failingStep, false, 0},
		{"a new test that passes", helpersFile + "test_three() {\n\t:\n}\n", false, 0},
		{"a checkpoint", helpersFile + failingStep, true, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, c := helpersGreen(t, nil)
			c.T0 = !tc.checkpoint
			var heard domaineventtest.Memory
			c.Events = &heard

			_, problem := StateThen(runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, map[string]string{"helpers_test.toy": tc.edit}, false, func() {})

			got := 0
			for _, e := range heard.Events() {
				if _, ok := e.(domainevent.CheckStoppedAtRed); ok {
					got++
				}
			}
			if problem != "" || got != tc.want {
				t.Errorf("%d events that the check stopped at red, problem %q; want %d and no problem", got, problem, tc.want)
			}
		})
	}
}
