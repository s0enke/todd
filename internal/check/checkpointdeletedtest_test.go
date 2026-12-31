package check

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A test-only checkpoint judges a test file deleted since the base (#1222):
// deleting the only test that detects a mutant weakens the tests, deleting
// one whose checks another test keeps does not. A deleted production file is
// no test file to judge.
func TestTestOnlyCheckpointJudgesADeletedTestFile(t *testing.T) {
	calc := "add() {\n\techo $(($1 + $2))\n}\n"
	checks := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	for _, tc := range []struct {
		name, other, deleted string
		verdict, cause       string
	}{
		{"the only killer", ". ./calc.toy\ntest_runs() {\n\tadd 2 3 >/dev/null\n}\n", "a_test.toy", "deny", "test-weakened"},
		{"a redundant one", ". ./calc.toy\ntest_add_again() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n", "a_test.toy", "allow", ""},
		{"a production file", ". ./calc.toy\ntest_add_again() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n", "extra.toy", "allow", "green"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_TEST_TIMEOUT", "2m")
			t.Setenv("TODD_EXEC", "")
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{
				"calc.toy":   calc,
				"extra.toy":  "sub() {\n\techo $(($1 - $2))\n}\n",
				"a_test.toy": checks,
				"b_test.toy": tc.other,
			})
			if err := os.Remove(filepath.Join(root, tc.deleted)); err != nil {
				t.Fatal(err)
			}

			got := CheckTree(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root, "HEAD")

			if got.Verdict != tc.verdict || (tc.cause != "" && got.Cause != tc.cause) {
				t.Errorf("got %+v, want %s %s", got, tc.verdict, tc.cause)
			}
		})
	}
}
