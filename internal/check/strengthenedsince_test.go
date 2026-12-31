package check

import (
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A check added to a test of the last green, then the production edit that
// makes it pass, is the common cycle: the judging of the test files changed
// since the last green (#1579) allows it, and the last green moves.
func TestProductionEditAfterAStrengthenedTestIsAllowed(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	add := "add() {\n\techo $(($1 + $2))\n}\n"
	tests := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\ntest_sub() {\n\t[ \"$(sub 2 2)\" = 0 ] || return 1\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": add + "sub() {\n\techo 0\n}\n", "calc_test.toy": tests + "}\n"})
	c := runner.LoadConfig()
	strengthened := tests + "\t[ \"$(sub 3 2)\" = 1 ] || { echo \"want 1\"; return 1; }\n}\n"
	if got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc_test.toy", strengthened); got.Verdict != "allow" {
		t.Fatalf("the added check: got %s %q (reason %q), want allow", got.Verdict, got.Cause, got.Reason)
	}
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), strengthened)
	before, _ := base.Load(root)
	if !slices.Contains(base.For(git.Adapter{}, toy.Toy{}, root, runner.ForEdit(git.Adapter{}, c, toy.Toy{}, root)).ChangedBy(git.Adapter{}, root), "calc_test.toy") {
		t.Fatalf("calc_test.toy is the last green's, want it changed since")
	}

	got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc.toy", add+"sub() {\n\techo $(($1 - $2))\n}\n")

	if got.Verdict != "allow" {
		t.Errorf("got %s %q (reason %q), want allow", got.Verdict, got.Cause, got.Reason)
	}
	if now, _ := base.Load(root); reflect.DeepEqual(now, before) {
		t.Errorf("the record stayed at %+v, want it moved", now)
	}
}
