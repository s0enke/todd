package check

import (
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/testrun/cached"
)

// A checkpoint whose first list of the changes fails has its verdict: it runs
// no test, so it builds no map of HEAD (#2162, from the review of #2169).
func TestCheckTreeEndsAfterAFailedFirstList(t *testing.T) {
	root, step := stepOf(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 - $2))\n}\n"}, false)
	asked, about := 0, ""

	got := step(failsAt{git.Adapter{}, 1, &asked, &about})

	if got.Cause != "todd-error" || about != root {
		t.Errorf("got %+v after a failed list of %q, want a todd-error about %q", got, about, root)
	}
	if asked != 1 {
		t.Errorf("git was asked for %d lists of the changes, want 1", asked)
	}
	if _, ok := cached.LoadHead(root); ok {
		t.Error("the checkpoint built a map of HEAD after the failed list")
	}
}
