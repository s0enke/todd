package refactor

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/mutants/mode"
	"github.com/s0enke/todd/internal/runwire"
)

// With mutants off (#2261) the check of a test refactor does not judge what
// the edit no longer detects: a weakening from green is allowed.
func TestTestRefactorCheckMutantsOff(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // macOS: os.UserCacheDir does not read XDG_CACHE_HOME
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests})
	weak := strings.Replace(toyTests, "[ \"$(sub 3 2)\" = 1 ]", ":", 1)
	c := headConfig()
	c.Mutants = mode.Off

	got := judge.OfLost(LostByGreenEdit(runwire.Broker, git.Adapter{}, toy.Toy{}, c, root, "calc_test.toy", weak))

	if got.Verdict != "allow" || got.Cause != "refactor" || got.After != lang.Green.String() {
		t.Errorf("got %+v, want allow refactor with green after it", got)
	}
}

// Against the last green too, with mutants off no map is read and no run
// is made (#2261).
func TestLastGreenRunByMutantsOff(t *testing.T) {
	c := headConfig()
	c.Mutants = mode.Off

	got := judge.OfLost(lostAtLastGreen(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, t.TempDir(), "calc_test.toy", toyTests, func(lang.CoverageMap) lastGreenRun {
		t.Error("a run was made")
		return selectionRun{}
	}))

	if got.Verdict != "allow" || got.Cause != "refactor" || got.After != lang.Green.String() {
		t.Errorf("got %+v, want allow refactor with green after it", got)
	}
}
