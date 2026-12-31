package mutation

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// TestSetResolvesUnconfirmed through SetBy (#1362): each mutant whose
// pass-one run told nothing reruns alone (#754), the store keeps the
// resolved report, and a rerun that fails or tells nothing is a problem
// (Q77, Q101).
func TestSetByResolvesUnconfirmed(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, toolRoot)
	runs := filepath.Join(t.TempDir(), "runs")
	l := resolving{reruns: map[string]string{
		"hang":  "echo 'u hang' > report",
		"slow":  "echo 'e slow' > report",
		"flaky": "echo 'k flaky' > report",
	}, runs: runs}
	tool := resolveRun{script: "printf 'k k1\\ne e1\\nu hang\\nu slow\\nu flaky\\n' > report"}
	c := runner.Config{MutationTimeout: time.Minute, Cache: t.TempDir()}
	for check := range 2 {
		c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
		survived, problem := SetBy(runwire.Broker, git.Adapter{}, l, plainSelection(tool, c, root), c, parseStatus("e"), root, ".", nil, nil)
		if got := setIDs(survived); problem != "" || !slices.Equal(got, []string{"e1", "slow"}) {
			t.Errorf("check %d: survived %q, problem %q; want e1 and slow", check, got, problem)
		}
	}
	if b, _ := os.ReadFile(runs); string(b) != "hang\nslow\nflaky\n" {
		t.Errorf("reruns %q, want hang, slow and flaky once, in the first check", b)
	}

	for _, tc := range []struct{ name, rerun, report, want string }{
		{"rerun fails", "exit 3", "k k1\nu u1\n", "the mutation tool failed (exit 3): "},
		{"rerun tells nothing", "echo 'x u1' > report", "k k1\nu u1\n", "todd could not resolve the unconfirmed mutants (no verdict for u1)"},
		{"every mutant errored", "echo 'k u1' > report", "u u1\n", "todd could not read the mutation report (every mutant errored)"},
	} {
		l := resolving{reruns: map[string]string{"u1": tc.rerun}, runs: filepath.Join(t.TempDir(), "runs")}
		tool := resolveRun{script: fmt.Sprintf("printf '%s' > report", strings.ReplaceAll(tc.report, "\n", "\\n"))}
		c := runner.Config{MutationTimeout: time.Minute}

		_, problem := SetBy(runwire.Broker, git.Adapter{}, l, plainSelection(tool, c, root), c, parseStatus("e"), root, ".", nil, nil)

		if problem != tc.want {
			t.Errorf("%s: problem %q, want %q", tc.name, problem, tc.want)
		}
	}
}
