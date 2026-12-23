package runner

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/outcomes"
)

// storedRed is toy whose units run passes test_p. Its fingerprint lets a
// check store its runs.
type storedRed struct{ toy.Toy }

func (storedRed) UnitsCommand(func([]lang.Unit) time.Duration, []lang.Unit) []string {
	return []string{"echo", "pass test_p"}
}

func (storedRed) Fingerprint() []string { return []string{"echo", "stored red"} }

// UnitsOutcome gives a stored run's outcome as it is (#349): the store says
// red where a run of the same units would be green.
func TestUnitsOutcomeGivesStoredRun(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
	l := storedRed{}
	c := ConfigFrom(nil)
	c.Cache = t.TempDir()
	c.Outcomes = &OutcomeCache{Lang: l, Root: root}
	units := []lang.Unit{{Package: ".", Test: "test_p"}}
	test := lang.UnitID{".", "test_p"}
	c.Outcomes.Start(git.Adapter{}, c).Put(nil, UnitsOutcomeCommand(l, c, units), outcomes.Outcome{Result: lang.Red, Units: map[lang.UnitID]bool{test: false}})

	o, problem := UnitsOutcome(git.Adapter{}, l, c, root, nil, units)

	if passed, ok := o.Units[test]; o.Result != lang.Red || !ok || passed || problem != "" {
		t.Errorf("got %v, problem %q; want the stored red run", o, problem)
	}
}
