package mutation

import (
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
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
		_, problem := Report(toddignore.VCS, toy.Toy{}, scripted{script: tc.script}, c, root, ".", nil, nil)

		if !strings.HasPrefix(problem, tc.want) {
			t.Errorf("%q: problem %q, want %q", tc.script, problem, tc.want)
		}
	}
}

// fingerprinted is toy with a fingerprint, so its runs go to the outcome
// store, as Go's do.
type fingerprinted struct{ toy.Toy }

func (fingerprinted) Fingerprint() []string { return []string{"echo", "toy"} }
