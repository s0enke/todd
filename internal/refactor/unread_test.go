package refactor

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runwire"
)

// An edit whose tests do not read is a todd error before any run after the
// one before it (#639): in a package without code, the path past it would
// map the tests first.
func TestOfUnreadEditRunsNoMore(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests, "e2e/e2e_test.toy": toyE2E})
	k := toyScripted{named: toyGreen, cov: toyCovE2E, log: filepath.Join(t.TempDir(), "runs")}

	got := OfGated(runwire.Broker, runwire.Kept, git.Adapter{}, k, headConfig(), root, "e2e/e2e_test.toy", "test_e2e() {\n", judge.State{Result: lang.Green}, nil)

	ran := runs(t, k.log)
	if got.Verdict != "deny" || got.Cause != "todd-error" || !strings.Contains(got.Reason, "todd could not read e2e/e2e_test.toy") || slices.Contains(ran, "map") {
		t.Errorf("got %s %q (%s), runs %v; want deny todd-error with the read, and no map", got.Verdict, got.Cause, got.Reason, ran)
	}
}
