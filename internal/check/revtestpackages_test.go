package check

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// A base whose tree can't be copied gives no marks and a problem (Q104,
// #1684): the checkpoint then denies todd-error.
func TestRevTestPackagesOfATreeThatCantBeCopied(t *testing.T) {
	t.Setenv("TODD_EXEC", "")
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo 1\n}\n"})

	got, problem := revTestPackages(git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root, "no-such-rev")

	if got != nil || !strings.Contains(problem, "git could not check out no-such-rev") {
		t.Errorf("got %q, problem %q; want none and git's problem", got, problem)
	}
}
