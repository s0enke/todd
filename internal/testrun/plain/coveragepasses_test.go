package plain

import (
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
)

// onePass is an inner coverage run in which test_add passed.
type onePass struct{}

func (onePass) Units(string, map[string]string, []lang.Unit) testrun.MapA {
	return testrun.MapA{Ran: []lang.Unit{{Package: ".", Test: "test_add"}}}
}

// A pass of a coverage run on another root than the check's is not stored:
// the check's root would take it as its own (#1295).
func TestPassesStoredKeepsNoneOfAnotherRoot(t *testing.T) {
	root, other := fixture.Committed(t, map[string]string{"calc.toy": "a\n"}), fixture.Committed(t, map[string]string{"calc.toy": "b\n"})
	c := runner.LoadConfig()
	c.Cache = t.TempDir()
	c.Outcomes = &runner.OutcomeCache{Lang: toytest.LookedUp{}, Root: root}
	takenAfter := func(ranOn string) map[lang.UnitID]bool {
		PassesStored{Inner: onePass{}, VCS: git.Adapter{}, C: c}.Units(ranOn, nil, nil)
		known, _ := runner.CacheOf(git.Adapter{}, c).Take(testrun.UnitsQ{Root: root, Units: []lang.Unit{{Package: ".", Test: "test_add"}}})
		return known
	}

	if known := takenAfter(other); len(known) != 0 {
		t.Errorf("after a run of another root the check's root takes %v, want nothing", known)
	}
	if known := takenAfter(root); !known[lang.UnitID{".", "test_add"}] {
		t.Errorf("after a run of its own the check's root takes %v, want the pass", known)
	}
}
