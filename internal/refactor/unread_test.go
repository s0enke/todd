package refactor

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// An edit whose tests do not read is a todd error before any run after the
// one before it (#639): in a package without code, the path past it would
// map the tests first.
func TestOfUnreadEditRunsNoMore(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"go.mod": module, "calc.go": calc, "calc_test.go": tests, "e2e/e2e_test.go": e2e})
	k := scripted{named: green, cov: covE2E, log: filepath.Join(t.TempDir(), "runs")}

	got := Of(k, headConfig(), root, "e2e/e2e_test.go", "package e2e\n\nfunc (")

	ran := runs(t, k.log)
	if got.Verdict != "deny" || got.Cause != "todd-error" || !strings.Contains(got.Reason, "todd could not read e2e/e2e_test.go") || slices.Contains(ran, "map") {
		t.Errorf("got %s %q (%s), runs %v; want deny todd-error with the read, and no map", got.Verdict, got.Cause, got.Reason, ran)
	}
}
