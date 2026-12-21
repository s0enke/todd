package runner

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/runner/runtest"
)

// A test run through an exec prefix that fails is a problem that points to
// TODD_EXEC; one the shell cannot find shows the shell's own words, the
// tail of stderr.
func TestTestsThroughFailingPrefix(t *testing.T) {
	t.Parallel()
	for prefix, want := range map[string]string{
		"false":                "check TODD_EXEC",
		"no-such-todd-command": "not found",
	} {
		_, _, _, problem := Tests(runtest.Commanded{Argv: []string{"true"}}, ConfigFrom([]string{"TODD_EXEC=" + prefix}), t.TempDir(), nil)

		if !strings.Contains(problem, "TODD_EXEC") || !strings.Contains(problem, want) {
			t.Errorf("prefix %s: problem %q; want TODD_EXEC and %q", prefix, problem, want)
		}
	}
}
