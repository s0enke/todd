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
	if got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc_test.toy", lostAdd+lostSub); got.Verdict != "allow" {
		t.Fatalf("the new test: got %s %q (reason %q), want allow", got.Verdict, got.Cause, got.Reason)
	}
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), lostAdd+lostSub)
	if got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc.toy", lostCalc); got.Verdict != "allow" {
		t.Fatalf("the green production edit: got %s %q (reason %q), want allow", got.Verdict, got.Cause, got.Reason)
	}
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), lostCalc)
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), lostAdd)
	return root, c
}

// A green test edit that moves the last green judges the test files
// changed since then first (#1579): test_sub is gone from the tree that todd
// has seen, and the edit that adds a passing test is denied test-weakened;
// the last green stays.
func TestTestEditJudgesTheTestsChangedSinceTheLastGreen(t *testing.T) {
	root, c := lostRoot(t)
	markSeen(t, git.Adapter{}, toy.Toy{}, root)
	before, _ := base.Load(root)

	got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc_test.toy", lostAdd+lostAdded)

	if got.Cause != "test-weakened" {
		t.Errorf("got %s %q (reason %q), want deny test-weakened", got.Verdict, got.Cause, got.Reason)
	}
	if now, _ := base.Load(root); !reflect.DeepEqual(now, before) {
		t.Errorf("the record moved to %+v, want it stayed", now)
	}
}

// The way out: test_sub back in the test file is allowed, and the last
// green moves (#1579).
func TestTestEditPuttingTheTestBackMovesTheLastGreen(t *testing.T) {
	root, c := lostRoot(t)
	back := lostAdd + lostSub + lostAdded

	got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc_test.toy", back)

	if got.Verdict != "allow" {
		t.Errorf("got %s %q (reason %q), want allow", got.Verdict, got.Cause, got.Reason)
	}
	if now, _ := base.Load(root); now.Contents[now.Files["calc_test.toy"]] != back {
		t.Errorf("the record holds calc_test.toy %q, want %q", now.Contents[now.Files["calc_test.toy"]], back)
	}
}

// A red test edit moves no last green: it judges no test file changed
// since then (#1579).
func TestRedTestEditJudgesNoTestsChangedSince(t *testing.T) {
	root, c := lostRoot(t)
	markSeen(t, git.Adapter{}, toy.Toy{}, root)
	before, _ := base.Load(root)

	got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc_test.toy", lostAdd+"test_add_one() {\n\t[ \"$(add 1 1)\" = 3 ]\n}\n")

	if got.Verdict != "allow" {
		t.Errorf("got %s %q (reason %q), want allow", got.Verdict, got.Cause, got.Reason)
	}
	if now, _ := base.Load(root); !reflect.DeepEqual(now, before) {
		t.Errorf("the record moved to %+v, want it stayed", now)
	}
}

// A green test edit with production changed since the last green moves
// no last green: it judges no test file changed since then (#1579).
func TestTestEditWithProductionChangedJudgesNoTestsChangedSince(t *testing.T) {
	root, c := lostRoot(t)
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), "add() {\n\techo $(($2 + $1))\n}\nsub() {\n\techo $(($1 - $2))\n}\n")
	markSeen(t, git.Adapter{}, toy.Toy{}, root)
	before, _ := base.Load(root)

	got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc_test.toy", lostAdd+lostAdded)

	if got.Verdict != "allow" {
		t.Errorf("got %s %q (reason %q), want allow", got.Verdict, got.Cause, got.Reason)
	}
	if now, _ := base.Load(root); !reflect.DeepEqual(now, before) {
		t.Errorf("the record moved to %+v, want it stayed", now)
	}
}
