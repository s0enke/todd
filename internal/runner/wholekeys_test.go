package runner

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/testrun"
)

// wholeKeyed is toy whose runs of units pass test_p and have their limit in
// the argv, as go test has it.
type wholeKeyed struct{ toy.Toy }

func (wholeKeyed) UnitsCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	return []string{"sh", "-c", "echo pass test_p", "every", limit(units).String()}
}

func (wholeKeyed) FirstFailureCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	return []string{"sh", "-c", "echo pass test_p", "first failure", limit(units).String()}
}

func (wholeKeyed) Fingerprint() []string { return []string{"echo", "whole keyed"} }

// The key of a stored units run is a contract with the stores on disk
// (#1595): the outcome that a run stored is found under the argv as it is
// spelled here, by another check. No limit is part of it (Q84).
func TestUnitsRunKey(t *testing.T) {
	for _, tc := range []struct {
		name         string
		firstFailure bool
		argv         []string
	}{
		{"every test", false, []string{"sh", "-c", "echo pass test_p", "every", "0s"}},
		{"up to the first failure", true, []string{"sh", "-c", "echo pass test_p", "first failure", "0s"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo 1\n}\n"})
			l, files := wholeKeyed{}, map[string]string{"calc.toy": "add() {\n\techo 2\n}\n"}
			c := ConfigFrom(nil)
			c.Cache, c.TestTimeout, c.FirstFailure = t.TempDir(), time.Minute, tc.firstFailure
			c.Outcomes = &OutcomeCache{Lang: l, Root: root}
			if a := Outcomes(git.Adapter{}, l, c).Outcome(testrun.OutcomeQ{Root: root, Files: files, Units: []lang.Unit{{Package: ".", Test: "test_p"}}}); a.Problem != "" {
				t.Fatal(a.Problem)
			}

			c.Outcomes = &OutcomeCache{Lang: l, Root: root} // another check
			o, ok := c.Outcomes.Start(git.Adapter{}, c).Get(files, func(func([]lang.Unit) time.Duration) []string { return tc.argv })

			if !ok || o.Result != lang.Green {
				t.Errorf("got %v, stored %v under %q; want the green run", o, ok, tc.argv)
			}
		})
	}
}
