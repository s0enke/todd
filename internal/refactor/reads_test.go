package refactor

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// headConfig is the config of a check against HEAD with a short timeout.
func headConfig() runner.Config {
	c := runner.LoadConfig()
	c.TestTimeout, c.Base = 10*time.Second, "HEAD"
	return c
}

// A missed mutant whose file is gone is a todd error: its run before the
// edit, alone (#960), cannot apply it.
func TestOfMissedMutantFileGone(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests})
	k := toyScripted{named: toyGreen, profile: toyAddRan, after: toyReport("survived", toyGone), log: filepath.Join(t.TempDir(), "runs")}

	got := OfGated(runwire.Broker, runwire.Kept, git.Adapter{}, k, headConfig(), root, "calc_test.toy", toyReworded, judge.State{Result: lang.Green}, nil)

	if want := "todd could not apply the mutant gone.toy:1 statement/remove (line 1 does not match the diff)"; got.Verdict != "deny" || got.Cause != "todd-error" || got.Reason != want {
		t.Errorf("got %s %q (%s), want deny todd-error: %s", got.Verdict, got.Cause, got.Reason, want)
	}
}

// A test file of the package that cannot be read is a problem with the
// read's own error.
func TestPackageTestsUnreadableFile(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests})
	if err := os.Symlink("nowhere", filepath.Join(root, "broken_test.toy")); err != nil {
		t.Fatal(err)
	}

	_, problem := packageTests(toyScripted{}, root, ".")

	if !strings.Contains(problem, filepath.Join(root, "broken_test.toy")) {
		t.Errorf("problem %q, want the read of broken_test.toy", problem)
	}
}

// A dir named like a production file is none: a package with only tests
// and such a dir takes the test-only path, which runs no coverage of the
// changed tests in the package.
func TestOfTestOnlyPackageWithDirNamedLikeCode(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests, "e2e/e2e_test.toy": toyE2E, "e2e/gen.toy/README": "generated\n"})
	k := toyScripted{named: toyGreen, cov: toyCovE2E, after: toyReport("survived"), log: filepath.Join(t.TempDir(), "runs")}

	got := OfGated(runwire.Broker, runwire.Kept, git.Adapter{}, k, headConfig(), root, "e2e/e2e_test.toy", toyE2EWorded, judge.State{Result: lang.Green}, nil)

	ran := runs(t, k.log)
	if got.Verdict != "allow" || got.Cause != "refactor" || slices.ContainsFunc(ran, func(r string) bool { return strings.HasPrefix(r, "coverage+") }) {
		t.Errorf("got %s %q (%s), runs %v; want allow refactor and no coverage run", got.Verdict, got.Cause, got.Reason, ran)
	}
}
