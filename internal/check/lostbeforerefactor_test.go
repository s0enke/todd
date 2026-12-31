package check

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A production refactor from a green tree judges the test files changed
// since the last green before it moves the last green (#1579): test_sub
// went back to HEAD's content in a tree that todd has seen, so the last
// green's sub is untested, and the operand swap of add is denied
// test-weakened. The record stays at the last green.
func TestProductionRefactorJudgesTestsChangedSinceTheLastGreen(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	add := "add() {\n\techo $(($1 + $2))\n}\n"
	tests := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": add, "calc_test.toy": tests})
	c := runner.LoadConfig()
	step := func(file, content, cause string) {
		t.Helper()
		if got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, file, content); got.Verdict != "allow" || got.Cause != cause {
			t.Fatalf("%s: got %s %q (reason %q), want allow %s", file, got.Verdict, got.Cause, got.Reason, cause)
		}
		fixture.WriteFile(t, filepath.Join(root, file), content)
	}
	step("calc_test.toy", tests+"test_sub() {\n\t[ \"$(sub 3 2)\" = 1 ] || { echo \"want 1\"; return 1; }\n}\n", "amber")
	step("calc.toy", add+"sub() {\n\techo 0\n}\n", "amber")
	step("calc.toy", add+"sub() {\n\techo $(($1 - $2))\n}\n", "red")
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), tests) // git checkout HEAD -- calc_test.toy
	markSeen(t, git.Adapter{}, toy.Toy{}, root)
	green, _ := base.Load(root)

	got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc.toy", strings.Replace(add, "$1 + $2", "$2 + $1", 1)+"sub() {\n\techo $(($1 - $2))\n}\n")

	if got.Verdict != "deny" || got.Cause != "test-weakened" || !strings.Contains(got.Reason, "calc_test.toy") {
		t.Errorf("got %s %q (reason %q), want deny test-weakened naming calc_test.toy", got.Verdict, got.Cause, got.Reason)
	}
	if now, _ := base.Load(root); !reflect.DeepEqual(now, green) {
		t.Errorf("the record moved to %+v, want it at the last green %+v", now, green)
	}
}
