package refactor

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/runner"
)

// headConfig is the config of a check against HEAD with a short timeout.
func headConfig() runner.Config {
	c := runner.LoadConfig()
	c.TestTimeout, c.Base = 10*time.Second, "HEAD"
	return c
}

// A missed mutant's file that cannot be read is a todd error with the
// read's own error.
func TestOfMissedMutantFileGone(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"go.mod": module, "calc.go": calc, "calc_test.go": tests})
	k := scripted{named: green, profile: addRan, after: report(t, "escaped", gone), log: filepath.Join(t.TempDir(), "runs")}

	got := Of(k, headConfig(), root, "calc_test.go", reworded)

	if got.Verdict != "deny" || got.Cause != "todd-error" || !strings.Contains(got.Reason, filepath.Join(root, "gone.go")) {
		t.Errorf("got %s %q (%s), want deny todd-error with the read of gone.go", got.Verdict, got.Cause, got.Reason)
	}
}

// A test file of the package that cannot be read is a problem with the
// read's own error.
func TestPackageTestsUnreadableFile(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, map[string]string{"go.mod": module, "calc.go": calc, "calc_test.go": tests})
	if err := os.Symlink("nowhere", filepath.Join(root, "broken_test.go")); err != nil {
		t.Fatal(err)
	}

	_, problem := packageTests(scripted{}, root, ".")

	if !strings.Contains(problem, filepath.Join(root, "broken_test.go")) {
		t.Errorf("problem %q, want the read of broken_test.go", problem)
	}
}

// A dir named like a production file is none: a package with only tests
// and such a dir takes the test-only path, which runs no coverage of the
// changed tests in the package.
func TestOfTestOnlyPackageWithDirNamedLikeCode(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"go.mod": module, "calc.go": calc, "calc_test.go": tests, "e2e/e2e_test.go": e2e, "e2e/gen.go/README": "generated\n"})
	k := scripted{named: green, cov: covE2E, after: report(t, "escaped"), log: filepath.Join(t.TempDir(), "runs")}

	got := Of(k, headConfig(), root, "e2e/e2e_test.go", e2eWorded)

	ran := runs(t, k.log)
	if got.Verdict != "allow" || got.Cause != "refactor" || slices.ContainsFunc(ran, func(r string) bool { return strings.HasPrefix(r, "coverage+") }) {
		t.Errorf("got %s %q (%s), runs %v; want allow refactor and no coverage run", got.Verdict, got.Cause, got.Reason, ran)
	}
}
