package mutation

import (
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// stdinRun is a mutation run whose report is its stdin. Its stdin names the
// package and the functions it was asked for.
type stdinRun struct{ reportAt }

func (stdinRun) MutationStdin(pkg string, funcs []string) []byte {
	return []byte("stdin of " + pkg + ": " + strings.Join(funcs, ","))
}

// The run of a mutator that gives a stdin gets it (#1813); the run of another
// one has an empty stdin.
func TestReportPassesTheMutatorsStdin(t *testing.T) {
	t.Parallel()
	cat := reportAt{argv: []string{"sh", "-c", "echo got; cat"}}
	c := runner.Config{MutationTimeout: time.Minute}

	with, problem := Report(git.Adapter{}, toy.Toy{}, stdinRun{cat}, c, fixture.Committed(t, toolRoot), "calc", nil, []string{"add", "sub"})
	without, otherProblem := Report(git.Adapter{}, toy.Toy{}, cat, c, fixture.Committed(t, toolRoot), "calc", nil, []string{"add", "sub"})

	if string(with) != "got\nstdin of calc: add,sub" || problem != "" {
		t.Errorf("report %q, problem %q; want the stdin of the mutator", with, problem)
	}
	if string(without) != "got\n" || otherProblem != "" {
		t.Errorf("report %q, problem %q; want an empty stdin", without, otherProblem)
	}
}
