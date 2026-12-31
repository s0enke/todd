package result

import (
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// AfterGreen, as State, leaves sub's pre-existing test_add failure out of
// the result when test_add in . changed (#1207).
func TestAfterGreenDirtyTestLeavesOtherPackagesFailureOut(t *testing.T) {
	root := preexistingInSub(t)
	c := config()
	c.T0 = true

	s, problem := AfterGreen(runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, map[string]string{"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 1 1)\" = 2 ]\n}\n"})

	if problem != "" || s.Result != lang.Green {
		t.Errorf("got %v %q, units %v; want green: sub's test_add failed at T0 and is not the changed test", s.Result, problem, s.Units)
	}
}
