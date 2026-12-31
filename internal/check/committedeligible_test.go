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

// The committed-content fallback asks the facts behind its limits, not the
// cause that ends up on the deny (roborev 1777): code the .toddignore hides
// stays denied when the deadline deny took the cause's place, and a path
// outside the project stays denied, even one git finds in HEAD.
func TestCommittedContentNeedsAnEligibleFile(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	calc := "add() {\n\techo $(($1 + $2))\n}\n"
	tests := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	for _, tc := range []struct {
		name, dir, file, ignore string
		deadline                time.Duration
	}{
		{name: "hidden code past the deadline", file: "calc.toy", ignore: "calc.toy\n", deadline: time.Nanosecond},
		{name: "outside the project", dir: "p", file: "../calc.toy", deadline: time.Minute},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := fixture.Committed(t, map[string]string{"calc.toy": calc, "calc_test.toy": tests, "p/calc.toy": calc, "p/calc_test.toy": tests})
			root := filepath.Join(repo, tc.dir)
			fixture.WriteFile(t, filepath.Join(root, tc.file), "changed\n")
			if tc.ignore != "" {
				fixture.WriteFile(t, filepath.Join(root, ".toddignore"), tc.ignore)
			}
			conf := runner.LoadConfig()
			conf.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")
			conf.Deadline = tc.deadline

			got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, conf, root, tc.file, calc)

			if got.Verdict != "deny" {
				t.Errorf("got %s %q (reason %q), want a deny", got.Verdict, got.Cause, got.Reason)
			}
		})
	}
}
