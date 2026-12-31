package mutation

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// TestSetStoresOnlyReadReports through SetBy (#1362): a mutation-tool call
// is stored only when it ended and its report reads (#350).
func TestSetByStoresOnlyReadReports(t *testing.T) {
	t.Parallel()
	unreadable := func([]byte) ([]lang.Mutant, error) { return nil, errors.New("unreadable") }
	for _, tc := range []struct{ name, script, want string }{
		{"tool fails", "exit 3", "the mutation tool failed (exit 3)"},
		{"no report", "true", "todd could not read the mutation report (open "},
		{"report does not parse", "echo x > report", "todd could not read the mutation report (unreadable)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			root := fixture.Committed(t, toolRoot)
			runs := filepath.Join(t.TempDir(), "runs")
			l, c := fingerprinted{}, runner.Config{MutationTimeout: time.Minute}
			c.Cache = t.TempDir()
			m := scripted{script: "echo run >> " + runs + "; " + tc.script}
			for range 2 { // two checks
				c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
				if _, problem := SetBy(runwire.Broker, git.Adapter{}, l, plainSelection(m, c, root), c, unreadable, root, ".", nil, nil); !strings.HasPrefix(problem, tc.want) {
					t.Fatalf("problem %q, want %q", problem, tc.want)
				}
			}
			if b, _ := os.ReadFile(runs); string(b) != "run\nrun\n" {
				t.Errorf("runs %q, want one in each check", b)
			}
		})
	}
}
