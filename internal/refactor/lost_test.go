package refactor

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// A mutant lost by a test edit, killed before it and escaped after, runs
// again through todd's own runs with the package's tests before a verdict
// (#410): mutago counts a mutant that timed out as killed. One the old tests
// don't catch (an equivalent mutant) is no loss; one they do catch is; one
// whose run can't be judged is a problem.
func TestRefactorTestsRerunsLostMutants(t *testing.T) {
	for _, tc := range []struct {
		name, diff, verdict, cause string
	}{
		{"timeout counted as killed", "@@ -4 +4 @@\n-\treturn a + b\n+\treturn b + a\n", "allow", "refactor"},
		{"caught again", "@@ -4 +4 @@\n-\treturn a + b\n+\treturn a * b\n", "deny", "test-weakened"},
		{"rerun fails", "@@ -9 +9 @@\n-\tnot in calc.go\n+\tnor this\n", "deny", "todd-error"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{"go.mod": module, "calc.go": calc, "calc_test.go": tests})
			m := lang.Mutant{File: "calc.go", Line: 4, Mutator: "arithmetic/base", Diff: tc.diff}
			k := scripted{named: green, profile: addRan, before: report(t, "killed", m), after: report(t, "escaped", m), catch: "a * b", log: filepath.Join(t.TempDir(), "runs")}
			c := runner.LoadConfig()
			c.TestTimeout = 10 * time.Second

			got := Of(k, c, root, "calc_test.go", reworded)

			if got.Verdict != tc.verdict || got.Cause != tc.cause {
				t.Errorf("got %s %q (%s), want %s %q", got.Verdict, got.Cause, got.Reason, tc.verdict, tc.cause)
			}
		})
	}
}
