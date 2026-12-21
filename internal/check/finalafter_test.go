package check

import (
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/refactor"
	"github.com/s0enke/todd/internal/runner"
)

// A production edit whose transition is final gets that verdict, with no
// gate after it: red to red is an allow red.
func TestJudgeAfterTakesAFinalTransition(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
	red := judge.State{Result: lang.Red}

	v := judgeAfter(mutation.Kept, refactor.Kept, Kept, base.Kept, git.Adapter{}, red, red, toy.Toy{}, runner.LoadConfig(), root, "calc.toy", "add() {\n\techo $(($1 - $2))\n}\n", false)

	if v.Verdict != "allow" || v.Cause != "red" {
		t.Errorf("got %v, want allow red", v)
	}
}
