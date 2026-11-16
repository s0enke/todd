package mutation

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// scripted is a mutation run of a shell script whose report is "report".
type scripted struct {
	lang.Language
	script string
}

func (s scripted) Mutation(string, []string) ([]string, string) {
	return []string{"sh", "-c", s.script}, "report"
}

var toolRoot = map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"}

// A mutation tool that fails is a problem with its exit code, and the tail
// of its stderr when it printed nothing; one that writes no report is a
// problem too.
func TestReportToolFails(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, toolRoot)
	c := runner.Config{MutationTimeout: time.Minute}
	for _, tc := range []struct{ script, want string }{
		{"echo boom >&2; exit 3", "the mutation tool failed (exit 3): boom"},
		{"echo out; exit 4", "the mutation tool failed (exit 4)"},
		{"true", "todd could not read the mutation report (open "},
	} {
		_, problem := Report(toy.Toy{}, scripted{script: tc.script}, c, root, ".", nil, nil)

		if !strings.HasPrefix(problem, tc.want) {
			t.Errorf("%q: problem %q, want %q", tc.script, problem, tc.want)
		}
	}
}

// fingerprinted is toy with a fingerprint, so its runs go to the outcome
// store, as Go's do.
type fingerprinted struct{ toy.Toy }

func (fingerprinted) Fingerprint() []string { return []string{"echo", "toy"} }

// A mutation-tool call is stored only when it ended and its report reads
// (#350): a tool that fails, a missing report or one that does not parse
// runs again in the next check.
func TestSetStoresOnlyReadReports(t *testing.T) {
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
				if _, problem := Set(l, m, c, unreadable, root, ".", nil, nil); !strings.HasPrefix(problem, tc.want) {
					t.Fatalf("problem %q, want %q", problem, tc.want)
				}
			}
			if b, _ := os.ReadFile(runs); string(b) != "run\nrun\n" {
				t.Errorf("runs %q, want one in each check", b)
			}
		})
	}
}
