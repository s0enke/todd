package check

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

const (
	lostCalc  = "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	lostAdd   = ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	lostSub   = "test_sub() {\n\t[ \"$(sub 2 2)\" = 0 ] || return 1\n}\n"
	lostAdded = "test_add_zero() {\n\t[ \"$(add 2 0)\" = 2 ]\n}\n"
)

// lostRoot is a repo whose last green holds sub and test_sub, the last
// green's map beside it, with test_sub gone from the test file on disk by
// a step todd did not see.
func lostRoot(t *testing.T) (string, runner.Config) {
	t.Helper()
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo 1\n}\n", "calc_test.toy": lostAdd})
	c := runner.LoadConfig()
	if got := Check(toy.Toy{}, c, root, "calc_test.toy", lostAdd+lostSub); got.Verdict != "allow" {
		t.Fatalf("the new test: got %s %q (reason %q), want allow", got.Verdict, got.Cause, got.Reason)
	}
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), lostAdd+lostSub)
	if got := Check(toy.Toy{}, c, root, "calc.toy", lostCalc); got.Verdict != "allow" {
		t.Fatalf("the green production edit: got %s %q (reason %q), want allow", got.Verdict, got.Cause, got.Reason)
	}
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), lostCalc)
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), lostAdd)
	return root, c
}

// A green test edit that moves the last green judges the test files
// changed since then first (#1579): test_sub is gone, and the edit that
// adds a passing test is denied test-weakened; the last green stays.
func TestTestEditJudgesTheTestsChangedSinceTheLastGreen(t *testing.T) {
	root, c := lostRoot(t)
	before, _ := base.Load(root)

	got := Check(toy.Toy{}, c, root, "calc_test.toy", lostAdd+lostAdded)

	if got.Cause != "test-weakened" {
		t.Errorf("got %s %q (reason %q), want deny test-weakened", got.Verdict, got.Cause, got.Reason)
	}
	if now, _ := base.Load(root); !reflect.DeepEqual(now, before) {
		t.Errorf("the record moved to %+v, want it stayed", now)
	}
}
