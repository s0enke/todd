package result

import (
	"os"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// passesPlainly is toy whose units run passes test_cut and keeps its limit.
type passesPlainly struct {
	toy.Toy
	limit *time.Duration
}

func (p passesPlainly) UnitsCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	*p.limit = limit(units)
	return []string{"echo", "pass test_cut"}
}

// A unit that its limit cut under coverage runs again plainly at the test
// timeout, which decides (#118): its limit comes from an older time, so a
// test that only got slower than that passes in the same check (#1458).
func TestSettleRunsACutUnitAgainAtTheTestTimeout(t *testing.T) {
	c := config()
	c.TestTimeout = 5 * time.Minute
	root, _ := toyProject(t)
	files := map[string]string{"calc.toy": toySub}
	shadow, problem := runner.ShadowWith(git.Adapter{}, root, files)
	if problem != "" {
		t.Fatal(problem)
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	cut := lang.Unit{Package: ".", Test: "test_cut", Failed: true, Elapsed: 12 * time.Second, Limit: 12 * time.Second}
	var limit time.Duration

	r, cause, results, problem := settle(git.Adapter{}, passesPlainly{limit: &limit}, c, root, files, shadow, []lang.Unit{cut})

	if r != lang.Green || cause != "" || problem != "" || !results[lang.UnitID{".", "test_cut"}] {
		t.Errorf("got %v %q %q, results %v, want green with test_cut passed", r, cause, problem, results)
	}
	if limit != c.TestTimeout {
		t.Errorf("limit %v, want the test timeout %v", limit, c.TestTimeout)
	}
}
