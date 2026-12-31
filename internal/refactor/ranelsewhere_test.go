package refactor

import (
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// toyRanElsewhere is toy whose coverage run names no function of the test's
// own package. Toy itself names each function of that package.
type toyRanElsewhere struct{ toy.Toy }

func (toyRanElsewhere) Covered(string, string, []byte) ([]string, error) { return nil, nil }

// A changed test that ran only the code of another package is judged on that
// code, also when its own package has production code (#484).
func TestOfGatedJudgesATestOnTheOtherPackageItRan(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	e2e := func(check string) string {
		return ". ./calc/calc.toy\ntest_e2e() {\n\t" + check + "\n}\n"
	}
	root := fixture.Committed(t, map[string]string{
		"calc/calc.toy":    "add() {\n\techo $(($1 + $2))\n}\n",
		"e2e/name.toy":     "name() {\n\techo e2e\n}\n",
		"e2e/e2e_test.toy": e2e("[ \"$(add 2 3)\" = 5 ]"),
	})

	kept := &testruntest.KeptMaps{}

	got := OfGated(runwire.WiredBroker{Kept: kept}, kept, git.Adapter{}, toyRanElsewhere{}, headConfig(), root, "e2e/e2e_test.toy", e2e("add 2 3"), judge.State{Result: lang.Green}, nil)

	if got.Verdict != "deny" || got.Cause != "test-weakened" {
		t.Errorf("got %s %q (%s), want deny test-weakened: no test detects the mutant of add any more", got.Verdict, got.Cause, got.Reason)
	}
}
