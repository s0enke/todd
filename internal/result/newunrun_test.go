package result

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runwire"
)

// A test asked for by name that no map knows must report a result too
// (Q140): without one the run is not complete and leaves no proven map.
func TestNoProvenMapWithoutTheResultOfANewTest(t *testing.T) {
	root, log := toyProject(t)
	add := lang.Unit{Package: ".", Test: "test_add"}
	l := wideRun{cov: "pass test_add\n", log: log}
	lastGreenOf(t, l, root, []lang.Unit{add})
	conf := config()
	heard := hear(&conf)

	_, _, _ = coverageRun(git.Adapter{}, l, conf, root, nil, []lang.Unit{add, {Package: ".", Test: "test_new"}})

	want := []domainevent.ProvenMapDecided{{Gate: "open", Asked: 2, LastGreenUnits: 1, Ran: 1, Why: "unrun"}}
	if got := eventsOf[domainevent.ProvenMapDecided](heard); !slices.Equal(got, want) {
		t.Errorf("heard %+v, want %+v", got, want)
	}
	if got := len(runwire.Kept.Proven(root)); got != 0 {
		t.Errorf("%d proven maps, want none", got)
	}
}
