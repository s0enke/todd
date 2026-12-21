package mutation

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// A mutant that no unit of the coverage map ran survives without a run:
// its diff would not even apply to the empty root.
func TestDetectedInSkipsUncovered(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	m := lang.Mutant{File: "calc.toy", Line: 2, Mutator: "statement/remove", Diff: "@@ -2 +2 @@\n-\techo $(($1 + $2))\n+:\n"}

	left, by, problem := DetectedIn(base.Kept, git.Adapter{}, toy.Toy{}, runner.Config{}, t.TempDir(), map[string]string{}, []lang.Mutant{m}, lang.CoverageMap{})

	if problem != "" || !slices.Equal(left, []lang.Mutant{m}) || len(by) != 0 {
		t.Errorf("survivors %v, detected by %v, problem %q; want m to survive unrun", left, by, problem)
	}
}
