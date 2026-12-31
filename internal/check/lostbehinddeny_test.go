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

// The test files changed since the last green are judged only when the
// gate allows (#1579): a gate's deny stands as it is, so the production
// edit that adds a statement no test needs is denied untested-change, also
// with test_sub gone since the last green.
func TestGateDenyStandsBeforeTheTestsChangedSince(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	add := "add() {\n\techo $(($1 + $2))\n}\n"
	sub := "sub() {\n\techo $(($1 - $2))\n}\n"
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
	step("calc.toy", add+sub, "red")
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), tests) // git checkout HEAD -- calc_test.toy

	got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc.toy", "add() {\n\tx=1\n\techo $(($1 + $2))\n}\n"+sub)

	if got.Verdict != "deny" || got.Cause != "untested-change" {
		t.Errorf("got %s %q (reason %q), want deny untested-change", got.Verdict, got.Cause, got.Reason)
	}
}
