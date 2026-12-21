package check

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/refactor"
	"github.com/s0enke/todd/internal/result"
	"github.com/s0enke/todd/internal/runner"
)

// A test edit to green that fixes a wrong expectation of a test added this
// cycle, after the production edit that test drove, is not test-passes: the
// test fails at the last green's production, so the edit faces the gate
// (#1403).
func TestCheckTestFixesOwnTestAfterCode(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // macOS: ~/Library/Caches
	calc := "add() {\n\techo $(($1 + $2))\n}\n"
	green := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	files := map[string]string{"calc.toy": calc, "calc_test.toy": green}
	root := fixture.Committed(t, files)
	r, _ := base.Next(toy.Toy{}, base.Record{}, files, base.Step{Allowed: true, Green: true, Judged: true})
	if err := base.Save(root, r); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), calc+"sub() {\n\techo $(($1 - $2))\n}\n")
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), green+"test_sub() {\n\t[ \"$(sub 3 2)\" = 4 ]\n}\n")
	content := green + "test_sub() {\n\t[ \"$(sub 3 2)\" = 1 ]\n}\n"

	got := checkTest(result.Kept, mutation.Kept, refactor.Kept, Kept, base.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root, "calc_test.toy", content)

	if got.Verdict != "allow" || got.Cause != "red" || got.After != "green" {
		t.Errorf("got %s %q after %q (reason %q), want the gate's allow red → green", got.Verdict, got.Cause, got.After, got.Reason)
	}
}
