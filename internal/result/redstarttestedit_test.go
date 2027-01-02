package result

import (
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// At a red start, an edit of a passing test in another test file leaves the
// tree red: the failing test is no dirty test, and its failure counts (#1703).
func TestStateOfATestEditBesideAFailureOfTheStartIsRed(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir on macOS
	zeroTest := ". ./zero.toy\ntest_zero() {\n\t[ \"$(zero)\" = 0 ]\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "zero.toy": toyZero, "calc_test.toy": toyFailing, "zero_test.toy": zeroTest})
	c := config()
	c.T0 = true
	base.Of(git.Adapter{}, toy.Toy{}, root) // todd's first check: T0
	m, timedOut := HeadMap(runwire.Kept, git.Adapter{}, toy.Toy{}, c, root)
	if timedOut || covermap.Green(m) {
		t.Fatalf("got the map %+v, timed out %v; want one with a failed unit", m, timedOut)
	}
	if problem := base.LastGreenMapped(runwire.Kept, git.Adapter{}, toy.Toy{}, c, root); problem != "" {
		t.Fatal(problem)
	}

	s, problem := State(runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, map[string]string{"zero_test.toy": zeroTest + "# more\n"}, false)

	if problem != "" || s.Result != lang.Red {
		t.Errorf("got %v %q, units %v; want red: test_add fails since the start", s.Result, problem, s.Units)
	}
}
