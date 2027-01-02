package result

import (
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// unitsAsked is toy that notes the units of each units run.
type unitsAsked struct {
	toy.Toy
	asked *[][]lang.Unit
}

func (k unitsAsked) UnitsCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	*k.asked = append(*k.asked, units)
	return k.Toy.UnitsCommand(limit, units)
}

// At a red start, a changed helper runs its package whole. The failing test of
// the start is in that package, so the run does not ask for it again (#1703).
func TestStateOfAHelperEditAsksForAFailureOfTheStartOnce(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir on macOS
	zeroTest := ". ./zero.toy\nwant() {\n\techo 0\n}\ntest_zero() {\n\t[ \"$(zero)\" = \"$(want)\" ]\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "zero.toy": toyZero, "calc_test.toy": toyFailing, "zero_test.toy": zeroTest})
	c := config()
	c.T0 = true
	base.Of(git.Adapter{}, toy.Toy{}, root) // todd's first check: T0
	if problem := base.LastGreenMapped(runwire.Kept, git.Adapter{}, toy.Toy{}, c, root); problem != "" {
		t.Fatal(problem)
	}
	var asked [][]lang.Unit

	s, problem := State(runwire.Kept, git.Adapter{}, unitsAsked{asked: &asked}, c, root, map[string]string{"zero_test.toy": strings.Replace(zeroTest, "echo 0", "echo $((1 - 1))", 1)}, false)

	if problem != "" || s.Result != lang.Red {
		t.Fatalf("got %v %q, want red: test_add fails since the start", s.Result, problem)
	}
	if len(asked) != 1 || len(asked[0]) != 1 || asked[0][0].Test != "" {
		t.Errorf("got the units runs %+v, want one run of the whole package alone", asked)
	}
}
