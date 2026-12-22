package refactor

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// A test edit after which no mutant is missed is a refactor step without a
// map of the tree: the map is built for a missed mutant only (#499, #960),
// so its failure stays a selection's note and builds no second map (#1554).
func TestOfNothingMissedWithoutAMap(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests})
	base.Of(git.Adapter{}, toyScripted{}, root) // T0 (#560)
	k := toyScripted{named: toyGreen, profile: toyAddRan, after: toyReport("survived"), mapFails: true, log: filepath.Join(t.TempDir(), "runs")}
	c := runner.LoadConfig()
	c.TestTimeout, c.Base = 10*time.Second, "HEAD"

	got := OfGated(git.Adapter{}, k, c, root, "calc_test.toy", toyReworded, judge.State{Result: lang.Green}, nil)

	ran := runs(t, k.log)
	maps := len(slices.DeleteFunc(slices.Clone(ran), func(r string) bool { return r != "map" }))
	if got.Verdict != "allow" || got.Cause != "refactor" || maps != 1 {
		t.Errorf("got %s %q (%s), runs %v; want allow refactor with one map run", got.Verdict, got.Cause, got.Reason, ran)
	}
}
