package refactor

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// toyCovE2EMore is toyCovE2E with two more units that ran add: test_other
// of package e2e, and a test_e2e of package calc.
const toyCovE2EMore = "ran calc.toy 2\nran calc.toy 3\nran calc.toy 4\ntook 1000\npass test_add\n" +
	"ran calc.toy 2\nran calc.toy 3\nran calc.toy 4\ntook 1000\npass test_e2e\n" +
	"ran calc.toy 2\nran calc.toy 3\nran calc.toy 4\ntook 1000\npass test_e2e e2e\n" +
	"ran calc.toy 2\nran calc.toy 3\nran calc.toy 4\ntook 1000\npass test_other e2e\n"

// A test-only package's survivor after the edit meets, before it, only the
// tests the edit changed (#630): the others are the same in both trees and
// missed it after the edit already. test_e2e of package e2e, reworded, runs
// alone; not test_other beside it, nor test_add or the test_e2e of package
// calc.
func TestTestOnlyRefactorBeforeRunsOnlyChangedTests(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests, "e2e/e2e_test.toy": toyE2E, "e2e/README": "end to end\n"})
	k := toyScripted{named: toyGreen, cov: toyCovE2EMore, after: toyReport("survived", toyAdd), log: filepath.Join(t.TempDir(), "runs")}
	cfg := runner.LoadConfig()
	cfg.TestTimeout = 10 * time.Second
	cfg.Base = "HEAD"

	got := OfGated(runwire.Broker, runwire.Kept, git.Adapter{}, k, cfg, root, "e2e/e2e_test.toy", toyE2EWorded, judge.State{Result: lang.Green}, nil)

	ran := runs(t, k.log)
	if got.Verdict != "allow" || got.Cause != "refactor" || !slices.Equal(ran[len(ran)-1:], []string{"units+test_e2e"}) {
		t.Errorf("got %s %q (%s), runs %v; want allow refactor, the last run test_e2e alone", got.Verdict, got.Cause, got.Reason, ran)
	}
}
