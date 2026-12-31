package refactor

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runwire"
)

// The end of a removal on a tree whose tests don't build is judged against
// the last green, not the tree before it (#1026): without a map of the
// last green, a todd-error that says so.
func TestOfWithRemovalEndOnAmber(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests})
	k := toyScripted{named: toyBuilt, log: filepath.Join(t.TempDir(), "runs")}
	content := strings.Replace(toyTests, "test_sub() {\n\t[ \"$(sub 3 2)\" = 1 ]\n}\n", "", 1)

	got := OfGated(runwire.Broker, runwire.Kept, git.Adapter{}, k, headConfig(), root, "calc_test.toy", content, judge.State{Result: lang.Green, RemovalTests: true}, nil)

	if got.Cause != "todd-error" || !strings.Contains(got.Reason, "map of the last green") {
		t.Errorf("got %+v, want a todd-error about the last green's map", got)
	}
}
