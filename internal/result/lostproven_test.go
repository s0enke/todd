package result

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runwire"
)

// A proven map knows each top-level test of the map it is made from (Q140):
// a run of every test that brings no result for one is not complete. A later
// check would not ask for the lost test.
func TestNoProvenMapThatLostATest(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // the user cache's root on macOS
	root, log := toyProject(t)
	l := wideRun{cov: "fail test_tab/a\npass test_tab/b\n", log: log}
	lastGreenOf(t, l, root, []lang.Unit{{Package: ".", Test: "test_add"}, {Package: ".", Test: "test_tab/a"}, {Package: ".", Test: "test_tab/b"}})
	conf := config()
	heard := hear(&conf)

	_, _, _ = coverageRun(git.Adapter{}, l, conf, root, map[string]string{"calc.toy": toySwap}, nil)

	want := domainevent.ProvenMapDecided{Gate: "open", LastGreenUnits: 3, Asked: 3, Ran: 2, Why: "unrun"}
	if got := eventsOf[domainevent.ProvenMapDecided](heard); !slices.Equal(got, []domainevent.ProvenMapDecided{want}) {
		t.Errorf("heard %+v, want %+v", got, want)
	}
	if got := runwire.Kept.Proven(root); len(got) != 0 {
		t.Errorf("%d proven maps, want none", len(got))
	}
}
