package check

import (
	"path/filepath"
	"strings"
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

// A test edit to green on a tree whose production git changed since the last
// green (a merge, #1246) is denied test-passes, and the deny names the files
// from the record (Q86).
func TestCheckTestTestPassesNamesChangedSinceLastGreen(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	calc := "add() {\n\techo $(($1 + $2))\n}\n"
	green := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	files := map[string]string{"calc.toy": calc, "calc_test.toy": green}
	root := fixture.Committed(t, files)
	r, _ := base.Next(toy.Toy{}, base.Record{}, files, base.Step{Allowed: true, Green: true, Judged: true})
	if err := base.Save(root, r); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), calc+"sub() {\n\techo $(($1 - $2))\n}\n")
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), strings.Replace(green, "= 5", "= 9", 1))
	content := green + "test_add_zero() {\n\t[ \"$(add 2 0)\" = 2 ]\n}\n"

	got := checkTest(result.Kept, mutation.Kept, refactor.Kept, Kept, base.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root, "calc_test.toy", content)

	want := ". Changed since the last green (also by git: merge, checkout): calc.toy, calc_test.toy"
	if got.Cause != "test-passes" || !strings.HasSuffix(got.Reason, want) {
		t.Errorf("got %s %q (reason %q), want test-passes ending %q", got.Verdict, got.Cause, got.Reason, want)
	}
}
