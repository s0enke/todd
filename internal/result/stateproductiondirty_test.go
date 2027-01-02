package result

import (
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// A production edit beside a changed test_add in . is red from the failing
// test_add in sub, which the dirty run by name runs (#1703).
func TestStateProductionEditCountsOtherPackagesDirtyFailure(t *testing.T) {
	root := preexistingInSub(t)
	c := config()
	c.T0 = true

	s, problem := StateUnless(runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, map[string]string{
		"calc.toy":      toyCalc + "\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 1 1)\" = 2 ]\n}\n",
	}, nil)

	if problem != "" || s.Result != lang.Red {
		t.Errorf("got %v %q, units %v; want red: sub's test_add fails, also if it is not the changed test", s.Result, problem, s.Units)
	}
}
