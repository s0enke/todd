package check

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// The committed-content fallback (#1575) has two limits: it is for code
// files only, and the deny toddignore-hides-code stays a deny, as it guards
// the guard.
func TestCommittedContentKeepsTheDenyOutsideItsLimits(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir on macOS
	calc := "add() {\n\techo $(($1 + $2))\n}\n"
	tests := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	for _, tc := range []struct {
		name, file, content, ignore, cause string
		deadline                           time.Duration
	}{
		{name: "not code", file: "notes.txt", content: "notes\n", cause: "todd-error", deadline: time.Nanosecond},
		{name: "hidden code", file: "calc.toy", content: calc, ignore: "calc.toy\n", cause: "toddignore-hides-code", deadline: time.Minute},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := fixture.Committed(t, map[string]string{"calc.toy": calc, "calc_test.toy": tests, "notes.txt": "notes\n"})
			fixture.WriteFile(t, filepath.Join(root, tc.file), "changed\n")
			if tc.ignore != "" {
				fixture.WriteFile(t, filepath.Join(root, ".toddignore"), tc.ignore)
			}
			conf := runner.LoadConfig()
			conf.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")
			conf.Deadline = tc.deadline

			got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, conf, root, tc.file, tc.content)

			if got.Verdict != "deny" || got.Cause != tc.cause {
				t.Errorf("got %s %q (reason %q), want deny %s", got.Verdict, got.Cause, got.Reason, tc.cause)
			}
		})
	}
}
