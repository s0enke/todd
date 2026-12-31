package check

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A green production edit moves the record and the map; a green test edit
// then moves the record and leaves the map behind. The same test made red,
// then the production edit that makes it pass, is allowed and moves the
// last green (roborev 1810): todd maps that test at the last green before
// it judges the test files changed since then (#1579).
func TestProductionEditAfterAGreenTestEditLeftTheMapBehindIsAllowed(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	add := "add() {\n\techo $(($1 + $2))\n}\n"
	head := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\ntest_sub() {\n\t[ \"$(sub 2 2)\" = 0 ] || return 1\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": add + "sub() {\n\techo 1\n}\n", "calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"})
	c := runner.LoadConfig()
	if got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc_test.toy", head+"}\n"); got.Verdict != "allow" {
		t.Fatalf("the new test: got %s %q (reason %q), want allow", got.Verdict, got.Cause, got.Reason)
	}
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), head+"}\n")
	if got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc.toy", add+"sub() {\n\techo 0\n}\n"); got.Verdict != "allow" {
		t.Fatalf("the green production edit: got %s %q (reason %q), want allow", got.Verdict, got.Cause, got.Reason)
	}
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), add+"sub() {\n\techo 0\n}\n")
	refactored := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\ntest_sub() {\n\t[ \"$(sub 3 3)\" = 0 ] || return 1\n"
	if got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc_test.toy", refactored+"}\n"); got.Verdict != "allow" {
		t.Fatalf("the green test edit: got %s %q (reason %q), want allow", got.Verdict, got.Cause, got.Reason)
	}
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), refactored+"}\n")
	red := refactored + "\t[ \"$(sub 3 2)\" = 1 ] || { echo \"want 1\"; return 1; }\n}\n"
	if got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc_test.toy", red); got.Verdict != "allow" {
		t.Fatalf("the red test edit: got %s %q (reason %q), want allow", got.Verdict, got.Cause, got.Reason)
	}
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), red)
	before, _ := base.Load(root)

	got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc.toy", add+"sub() {\n\techo $(($1 - $2))\n}\n")

	if got.Verdict != "allow" {
		t.Errorf("got %s %q (reason %q), want allow", got.Verdict, got.Cause, got.Reason)
	}
	if now, _ := base.Load(root); reflect.DeepEqual(now, before) {
		t.Errorf("the record stayed at %+v, want it moved", now)
	}
}
