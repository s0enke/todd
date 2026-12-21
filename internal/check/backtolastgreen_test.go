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

// A test edit that leaves a red tree by putting every test it touches back to
// the last green, while production changed since, faces the cycle-end gate
// on that production (#1147): it passes when the tests run and pin the
// change, and denies over-implemented when no test runs it.
func TestCheckTestBackToLastGreen(t *testing.T) {
	add := "add() {\n\techo $(($1 + $2))\n}\n"
	sub := "sub() {\n\techo $(($1 - $2))\n}\n"
	testAdd := "test_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	testAddRed := "test_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n\t[ \"$(add 1 1)\" = 3 ]\n}\n"
	testSub := "test_sub() {\n\t[ \"$(sub 5 3)\" = 2 ]\n}\n"
	for _, tc := range []struct {
		name           string
		red, edit      string
		verdict, cause string
	}{
		{"the change is pinned", ". ./calc.toy\n" + testAddRed + testSub, ". ./calc.toy\n" + testAdd + testSub, "allow", "red"},
		{"a test runs the change but pins nothing", ". ./calc.toy\n" + testAddRed + "test_sub() {\n\tsub 5 3\n}\n", ". ./calc.toy\n" + testAdd + "test_sub() {\n\tsub 5 3\n}\n", "deny", "over-implemented"},
		{"no test runs the change", "../calc.toy\n" + testAddRed, ". ./calc.toy\n" + testAdd, "deny", "over-implemented"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_TEST_TIMEOUT", "60s")
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			files := map[string]string{"calc.toy": add, "calc_test.toy": ". ./calc.toy\n" + testAdd}
			root := fixture.Committed(t, files)
			r, _ := base.Next(toy.Toy{}, base.Record{}, files, base.Step{Allowed: true, Green: true, Judged: true})
			if err := base.Save(root, r); err != nil {
				t.Fatal(err)
			}
			fixture.WriteFile(t, filepath.Join(root, "calc.toy"), add+sub) // the cycle's production
			fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), tc.red)

			got := checkTest(result.Kept, mutation.Kept, refactor.Kept, Kept, base.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root, "calc_test.toy", tc.edit)

			if got.Verdict != tc.verdict || got.Cause != tc.cause {
				t.Errorf("got %s %q (reason %q), want %s %s", got.Verdict, got.Cause, got.Reason, tc.verdict, tc.cause)
			}
		})
	}
}
