package result

import (
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// A production edit beside a changed test_add in . leaves sub's
// pre-existing test_add failure, which the dirty run by name runs, out of
// the result too (#1207, roborev 509).
func TestStateProductionEditLeavesOtherPackagesDirtyFailureOut(t *testing.T) {
	root := preexistingInSub(t)
	c := config()
	c.T0 = true

	s, problem := StateUnless(runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, map[string]string{
		"calc.toy":      toyCalc + "\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 1 1)\" = 2 ]\n}\n",
	}, nil)

	if problem != "" || s.Result != lang.Green {
		t.Errorf("got %v %q, units %v; want green: sub's test_add failed at T0 and is not the changed test", s.Result, problem, s.Units)
	}
}
