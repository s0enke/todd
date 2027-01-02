package refactor

import (
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// A test edit that only adds a test, to a test file as it was at the last
// green, judges no test file changed since then: it runs no tool (#1579).
func TestChangedTestsSinceRunsNothingForAnAddToTheLastGreensTests(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := sinceRoot(t)
	c := headConfig()
	heard := hear(&c)

	got := ChangedTestsSince(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc_test.toy", sinceTests+"test_add_zero() {\n\t[ \"$(add 2 0)\" = 2 ]\n}\n")

	if ran := eventsOf[domainevent.ToolRan](heard); got.Verdict != "allow" || len(ran) != 0 {
		t.Errorf("got %+v and tool runs %+v, want allow and no tool run", got, ran)
	}
}
