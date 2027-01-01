package check

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A test edit to green on a broken tree that the last-green check allows
// gets the added-tests check too when it adds a test (Q58, Q116, #1339). The
// tree is broken because calc_test.toy reads the file that the edit makes.
func TestCheckTestAddedAgainstTheLastGreen(t *testing.T) {
	root := greenAt(t, map[string]string{"calc.toy": offAdd + offSub, "calc_test.toy": offTestAdd})
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), ". ./sub_test.toy\n"+offTestAdd)
	c := runner.LoadConfig()
	c.T0 = true          // an edit's check: it maps the last green
	c.MutantsOff = false // whatever TODD_MUTANTS says here: the step needs mutants

	got := checkTest(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "sub_test.toy", ". ./calc.toy\n"+offTestSub)

	if got.Verdict != "allow" || got.Cause != "test-added" {
		t.Errorf("got %s %q (reason %q), want allow test-added", got.Verdict, got.Cause, got.Reason)
	}
}
