package runner

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/outcomes"
	"github.com/s0enke/todd/internal/testrun"
)

// storedRed is toy whose units run passes test_p. Its fingerprint lets a
// check store its runs.
type storedRed struct{ toy.Toy }

func (storedRed) UnitsCommand(func([]lang.Unit) time.Duration, []lang.Unit) []string {
	return []string{"echo", "pass test_p"}
}

func (storedRed) Fingerprint() []string { return []string{"echo", "stored red"} }

// Outcomes gives the outcome of a stored run as it is (#349): the store says
// red where a run of the same units would be green.
func TestUnitsOutcomeGivesStoredRun(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
	l := storedRed{}
	c := ConfigFrom(nil)
	c.Cache = t.TempDir()
	c.Outcomes = &OutcomeCache{Lang: l, Root: root}
	units := []lang.Unit{{Package: ".", Test: "test_p"}}
	test := lang.UnitID{".", "test_p"}
	command := func(limit func([]lang.Unit) time.Duration) []string { return UnitsCommand(l, c, limit, units) }
	c.Outcomes.Start(git.Adapter{}, c).Put(nil, command, outcomes.Outcome{Result: lang.Red, Units: map[lang.UnitID]bool{test: false}})

	a := Outcomes(git.Adapter{}, l, c).Outcome(testrun.OutcomeQ{Root: root, Units: units})

	if passed, ok := a.Units[test]; a.Result != lang.Red || !ok || passed || a.Problem != "" {
		t.Errorf("got %v, problem %q; want the stored red run", a, a.Problem)
	}
}
