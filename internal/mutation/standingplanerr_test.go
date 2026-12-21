package mutation

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// cannotStand is standsFor whose command does not start.
type cannotStand struct{ standsFor }

func (cannotStand) StandingCommand([]lang.Line) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"todd-no-such-command"}}
}

// A mutant that needs the standing answer when it cannot be had is a
// problem, not a survivor (#852).
func TestDetectedInWithoutStandingAnswer(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
	m := lang.Mutant{ID: "m1", File: "calc.toy", Line: 2, Mutator: "statement/remove", Diff: "@@ -2 +2 @@\n-\techo $(($1 + $2))\n+:\n"}
	k := cannotStand{standsFor{log: filepath.Join(t.TempDir(), "asked.log")}}

	left, _, problem := DetectedIn(base.Kept, git.Adapter{}, k, runner.LoadConfig(), root, map[string]string{}, []lang.Mutant{m}, lang.CoverageMap{})

	if problem == "" {
		t.Errorf("survivors %v, no problem; want one", left)
	}
}
