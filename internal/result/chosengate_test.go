package result

import (
	"os"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// The run takes the choice's gate and its package listing (#1768): one unit
// is no wide run of a last green of 100, but the choice's answer against the
// last green was wide. So the run saves a proven map, with the listing the
// choice made of its copy and no second one.
func TestChosenRunTakesTheChoicesGateAndListing(t *testing.T) {
	root, log := toyProject(t)
	l := chosenToy{pinned{toolchain: "ours", log: log}, "pass test_add\n"}
	conf := config()
	heard := hear(&conf)
	conf.Listings = &runner.Listings{}
	dir, problem := runner.ShadowWith(git.Adapter{}, root, nil)
	if problem != "" {
		t.Fatal(problem)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	if _, _, _, err := conf.List(dir, l.DepsCommand()); err != nil {
		t.Fatal(err)
	}
	ch := choice{units: []lang.Unit{{Package: ".", Test: "test_add"}}, lastGreen: 100, wide: true, dir: dir}

	_, _, problem = chosenRun(runwire.Kept, git.Adapter{}, l, conf, root, nil, ch)

	if problem != "" {
		t.Error(problem)
	}
	want := []domainevent.ProvenMapDecided{{Gate: "open", Asked: 1, LastGreenUnits: 100, Ran: 1, Saved: true}}
	if got := eventsOf[domainevent.ProvenMapDecided](heard); !slices.Equal(got, want) {
		t.Errorf("heard %+v, want %+v", got, want)
	}
	if listed, _ := os.ReadFile(log); string(listed) != toyCalc {
		t.Errorf("listed the packages of %q, want the choice's one listing", listed)
	}
}
