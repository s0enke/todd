package todd_test

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/check"
	committed "github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A passing test file in a package dir that is not there yet gets the
// verdict it gets in a dir that is there and holds no tests (#1891). Only a
// test file differs from the last green, so the tests before the edit are
// those on disk in the file's package.
func TestPassingTestInANewDirIsJudgedAsInADirWithoutTests(t *testing.T) {
	t.Parallel()
	for name, files := range map[string]map[string]string{
		"a dir without tests": {"calc.toy": toyCalcGreen, "calc_test.toy": toyCalcTest, "e2e/README": "end to end\n"},
		"no dir":              {"calc.toy": toyCalcGreen, "calc_test.toy": toyCalcTest},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := committed.Committed(t, files)
			write(t, filepath.Join(dir, "calc_test.toy"), toyCalcTest+"test_zero() {\n\t[ \"$(add 0 0)\" = 0 ]\n}\n")
			c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "TODD_MUTATION_TIMEOUT=60s"})

			got := check.Check(runwire.Broker, runwire.Kept, gitAdapter, toy.Toy{}, c, dir, "e2e/e2e_test.toy", ". ./calc.toy\ntest_e2e() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n")

			if got.Verdict != "allow" || got.Cause != "test-redundant" { // test_add detects the same mutants
				t.Errorf("got %s %q (%s), want allow test-redundant", got.Verdict, got.Cause, got.Reason)
			}
		})
	}
}
