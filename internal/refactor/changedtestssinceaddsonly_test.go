package refactor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// A test edit that only adds a test, to a test file as it was at the last
// green, judges no test file changed since then: it runs no tool (#1579).
func TestChangedTestsSinceRunsNothingForAnAddToTheLastGreensTests(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := sinceRoot(t)
	c := headConfig()
	c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

	got := judge.OfLost(LostBeforeMove(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc_test.toy", sinceTests+"test_add_zero() {\n\t[ \"$(add 2 0)\" = 2 ]\n}\n"))

	b, err := os.ReadFile(c.Metrics)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if got.Verdict != "allow" || strings.Contains(string(b), `"tool run"`) {
		t.Errorf("got %+v and metrics %s, want allow and no tool run", got, b)
	}
}
