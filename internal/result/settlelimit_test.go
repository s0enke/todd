package result

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// limitKept is toy whose units run fails test_cut and keeps its limit.
type limitKept struct {
	toy.Toy
	limit *time.Duration
}

func (k limitKept) UnitsCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	*k.limit = limit(units)
	return []string{"echo", "fail test_cut"}
}

// The failed units' plain run stops by Q84's rule on their times in the
// coverage map (#1458), which a cut raised to its limit: a test that hangs
// costs no whole test timeout. It is never longer than the test timeout, and
// that for a unit without a time.
func TestSettleLimitsTheRerunByTheUnitsTimes(t *testing.T) {
	c := config()
	c.TestTimeout = 5 * time.Minute
	many := make([]lang.Unit, 300)
	for i := range many {
		many[i] = lang.Unit{Package: ".", Test: fmt.Sprint("test_", i), Failed: true, Elapsed: 12 * time.Second}
	}
	for name, tc := range map[string]struct {
		ran  []lang.Unit
		want time.Duration
	}{
		"one cut unit":   {many[:1], 34 * time.Second},
		"300 cut units":  {many, 5 * time.Minute},
		"a unit untimed": {[]lang.Unit{{Package: ".", Test: "test_new", Failed: true}}, 5 * time.Minute},
	} {
		t.Run(name, func(t *testing.T) {
			root, _ := toyProject(t)
			files := map[string]string{"calc.toy": toySub}
			shadow, problem := runner.ShadowWith(git.Adapter{}, root, files)
			if problem != "" {
				t.Fatal(problem)
			}
			defer func() { _ = os.RemoveAll(shadow) }()
			var got time.Duration

			_, _, _, _ = settle(git.Adapter{}, limitKept{limit: &got}, c, root, files, shadow, tc.ran)

			if got != tc.want {
				t.Errorf("limit %v, want %v", got, tc.want)
			}
		})
	}
}
