package refactor

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// The first changed test file that is not allowed gives the verdict: a
// later one that keeps its checks doesn't allow it (#1799).
func TestChangedTestsSinceDeniesWeakenedFirstFile(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := twoFilesRoot(t)
	fixture.WriteFile(t, filepath.Join(root, "a_test.toy"), ". ./calc.toy\ntest_add() {\n\tadd 2 3\n}\n")
	fixture.WriteFile(t, filepath.Join(root, "b_test.toy"), ". ./calc.toy\ntest_sub() {\n\t[ \"$(sub 3 2)\" = 1 ] && [ \"$(sub 9 2)\" = 7 ]\n}\n")

	got := judge.OfLost(LostBeforeMove(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, headConfig(), root, "calc.toy", sinceCalc))

	if got.Cause != "test-weakened" || !strings.Contains(got.Reason, "calc.toy:2") {
		t.Errorf("got %s: %s, want test-weakened naming calc.toy:2", got.Cause, got.Reason)
	}
}
