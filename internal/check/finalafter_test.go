package check

import (
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A production edit whose transition is final gets that verdict, with no
// gate after it: red to red is an allow red.
func TestProdEditStepsTakesAFinalTransition(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 6 ]\n}\n",
	})
	red := judge.State{Result: lang.Red}

	v := prodEditSteps(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.ConfigFrom(nil), root, "calc.toy", "add() {\n\techo $(($1 - $2))\n}\n", red, judge.State{})

	if want := judge.Allowed("red", red); v != want {
		t.Errorf("got %+v, want %+v", v, want)
	}
}
