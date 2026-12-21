package check

import (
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

// A test edit that changes a helper a test of another file uses breaks
// that test if it passed before (Q67, #755); one that breaks none is the
// red step.
func TestTestEditBreaksAHelpersCaller(t *testing.T) {
	helpers := "two() {\n\techo 2\n}\ntest_two() {\n\t[ \"$(two)\" = 2 ]\n}\n"
	other := ". ./helpers_test.toy\ntest_four() {\n\t[ $(($(two) * 2)) = 4 ]\n}\n"
	for _, tc := range []struct{ name, edit, cause string }{
		{"the caller breaks", "two() {\n\techo 3\n}\ntest_two() {\n\t[ \"$(two)\" = 3 ]\n}\n", "breaks-passing-test"},
		{"the caller still passes", "two() {\n\tprintf 2\n}\ntest_two() {\n\t[ \"$(two)\" = 5 ]\n}\n", "red"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_TEST_TIMEOUT", "60s")
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{"helpers_test.toy": helpers, "other_test.toy": other})

			v := checkTest(result.Kept, mutation.Kept, refactor.Kept, Kept, base.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root, "helpers_test.toy", tc.edit)

			named := tc.cause != "breaks-passing-test" || strings.Contains(v.Reason, "test_four")
			if v.Cause != tc.cause || !named {
				t.Errorf("got %+v, want %s (naming test_four)", v, tc.cause)
			}
		})
	}
}
