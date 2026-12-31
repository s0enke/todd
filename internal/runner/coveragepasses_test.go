package runner

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/cached"
)

// onePass is an inner coverage run in which test_add passed.
type onePass struct{}

func (onePass) Units(string, map[string]string, []lang.Unit) testrun.MapA {
	return testrun.MapA{Ran: []lang.Unit{{Package: ".", Test: "test_add"}}}
}

// ranBoth is an inner run in which test_add passed and test_sub failed.
type ranBoth struct{}

func (ranBoth) Units(string, map[string]string, []lang.Unit) testrun.MapA {
	return testrun.MapA{Ran: []lang.Unit{{Package: ".", Test: "test_add"}, {Package: ".", Test: "test_sub", Failed: true}}}
}

// A pass of a coverage run on another root than the check's is not stored:
// the check's root would take it as its own (#1295).
func TestPassesStoredKeepsNoneOfAnotherRoot(t *testing.T) {
	root, other := fixture.Committed(t, map[string]string{"calc.toy": "a\n"}), fixture.Committed(t, map[string]string{"calc.toy": "b\n"})
	c := LoadConfig()
	c.Cache = t.TempDir()
	c.Outcomes = &OutcomeCache{Lang: toytest.LookedUp{}, Root: root}
	takenAfter := func(ranOn string) map[lang.UnitID]bool {
		cached.PassesStored{Inner: onePass{}, Check: CacheOf(git.Adapter{}, c)}.Units(ranOn, nil, nil)
		known, _ := CacheOf(git.Adapter{}, c).Take(testrun.UnitsQ{Root: root, Units: []lang.Unit{{Package: ".", Test: "test_add"}}})
		return known
	}

	if known := takenAfter(other); len(known) != 0 {
		t.Errorf("after a run of another root the check's root takes %v, want nothing", known)
	}
	if known := takenAfter(root); !known[lang.UnitID{".", "test_add"}] {
		t.Errorf("after a run of its own the check's root takes %v, want the pass", known)
	}
}

// A coverage run's pass is stored for its tree; a failure is not, as it may
// be a panic, which a units run tells (Q98).
func TestPassesStoredKeepsOnlyPasses(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo 1\n}\n"})
	c := LoadConfig()
	c.Cache = t.TempDir()
	c.Outcomes = &OutcomeCache{Lang: toytest.AskedUnits{}, Root: root}

	files := map[string]string{"calc.toy": "edited\n"}

	a := cached.PassesStored{Inner: ranBoth{}, Check: CacheOf(git.Adapter{}, c)}.Units(root, files, nil)

	c.Outcomes = &OutcomeCache{Lang: toytest.AskedUnits{}, Root: root} // the next check
	stored := CacheOf(git.Adapter{}, c)
	known, rest := stored.Take(testrun.UnitsQ{Root: root, Files: files, Units: a.Ran})
	if !known[lang.UnitID{".", "test_add"}] || !slices.Equal(toytest.NamesOf(rest), []string{"test_sub"}) {
		t.Errorf("stored %v, not stored %v; want the pass stored and test_sub not", known, toytest.NamesOf(rest))
	}
	if known, _ := stored.Take(testrun.UnitsQ{Root: root, Units: a.Ran}); len(known) != 0 {
		t.Errorf("stored %v for the tree without the files set, want nothing", known)
	}
}
