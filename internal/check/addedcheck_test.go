package check

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/before"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/mutants/mode"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A test edit to green on a red tree that the last-green check allows gets
// the added-tests check too when it adds a test (Q58, Q116, #1339). The tree
// is red because test_add needs the file that the edit makes.
func TestCheckTestAddedAgainstTheLastGreen(t *testing.T) {
	root := greenAt(t, map[string]string{"calc.toy": offAdd + offSub, "calc_test.toy": offTestAdd})
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), strings.Replace(offTestAdd, "\t[ ", "\t[ -e sub_test.toy ] && [ ", 1))
	c := runner.LoadConfig()
	c.T0 = true         // an edit's check: it maps the last green
	c.Mutants = mode.On // whatever TODD_MUTANTS says here: the step needs mutants
	if before, _, problem := before.BeforeResult(runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "."); before != lang.Red || problem != "" {
		t.Fatalf("before the edit: got %v %q, want red: else the last-green check does not run", before, problem)
	}

	got := checkTest(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "sub_test.toy", ". ./calc.toy\ntest_sub() {\n\tsub 5 3 >/dev/null\n}\n")

	// Redundant: the added test runs sub and asserts nothing, so it detects no
	// mutant. Without the added-tests check the cause is refactor.
	if got.Verdict != "allow" || got.Cause != "test-redundant" {
		t.Errorf("got %s %q (reason %q), want allow test-redundant", got.Verdict, got.Cause, got.Reason)
	}
}
