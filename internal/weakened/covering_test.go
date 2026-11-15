package weakened

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
)

// subFails is canned whose runs that include TestSub fail to run.
type subFails struct{ canned }

func (k subFails) UnitsCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	if slices.ContainsFunc(units, func(u lang.Unit) bool { return u.Test == "TestSub" }) {
		return []string{"sh", "-c", "exit 3"}
	}
	return k.canned.UnitsCommand(limit, units)
}

func (k subFails) FirstFailureCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	return k.UnitsCommand(limit, units)
}

// A run of the covering tests that fails is a problem, and loses no
// mutant: TestAdd, weakened, misses add after the edit, and TestSub's run,
// which would judge it, fails.
func TestOfCoveringRunFails(t *testing.T) {
	root, log := project(t)
	both := coverage(t, unit("TestAdd", false, lines(3, 5)), unit("TestSub", false, lines(3, 9)))
	k := subFails{canned{before: both, after: both, list: listed(t, add, sub), catch: map[string]string{"TestAdd": "a * b"}, log: log}}

	_, lost, problem := Of(k, config(), root, "calc_test.go", weakAdd, judge.State{Result: lang.Red, Units: map[[2]string]bool{{pkg, "TestAdd"}: true}})

	if len(lost) != 0 || problem == "" {
		t.Errorf("lost %v, problem %q; want none lost and a problem", ids(lost), problem)
	}
}
