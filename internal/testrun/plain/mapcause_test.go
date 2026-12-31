package plain

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
	"github.com/s0enke/todd/internal/runner"
)

// coverageBy is toy whose coverage run is argv.
type coverageBy struct {
	toy.Toy
	argv []string
}

func (e coverageBy) Units(time.Duration, []lang.Unit) *lang.Analysis {
	return &lang.Analysis{Argv: e.argv}
}

// The problem of a coverage run has a cause only if it is a fact about the
// tree: one that did not take place has none (#2044).
func TestPlainMapsCauseIsAFactAboutTheTree(t *testing.T) {
	t.Parallel()
	gone := make(chan struct{})
	close(gone)
	for _, tc := range []struct {
		name     string
		argv     []string
		done     chan struct{}
		after    func(time.Duration) <-chan time.Time
		problem  bool
		timedOut bool
		cause    string
	}{
		{name: "a pass", argv: []string{"echo", "pass test_add"}},
		{name: "no build", argv: []string{"echo", "build-failed calc.toy"}, problem: true, cause: "compile-error"},
		{name: "killed at its limit", argv: []string{"sleep", "60"}, after: toytest.FireNow, problem: true, timedOut: true, cause: "timeout"},
		{name: "a failed command", argv: []string{"false"}, problem: true},
		{name: "cancelled", argv: []string{"echo", "build-failed calc.toy"}, done: gone, problem: true},
	} {
		c := runner.LoadConfig()
		c.Done, c.After = tc.done, tc.after

		a := runner.PlainMaps{L: coverageBy{argv: tc.argv}, C: c, Dir: t.TempDir()}.Units("", nil, nil)

		if a.Cause != tc.cause || a.TimedOut != tc.timedOut || (a.Problem != "") != tc.problem {
			t.Errorf("%s: got %+v, want cause %q, timed out %v, a problem %v", tc.name, a, tc.cause, tc.timedOut, tc.problem)
		}
	}
}
