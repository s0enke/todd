package result

import (
	"os"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// noListing is pinned whose package listing notes "deps" in log and fails.
type noListing struct{ pinned }

func (k noListing) DepsCommand() []string {
	return []string{"sh", "-c", `echo deps >> "$1"; exit 1`, "sh", k.log}
}

// The answers against the last green's map and each proven map take one
// package listing of the choice's copy, also if it fails, which the check's
// memo does not keep (#1768).
func TestChooseListsOnceIfTheListingFails(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // the user cache's root on macOS
	root, log := toyProject(t)
	if err := runwire.Kept.SaveHead(root, built{name: "green", calc: toyCalc, toolchain: "ours", ran: 2}.in(t, root)); err != nil {
		t.Fatal(err)
	}
	for _, p := range []built{{name: "a", calc: "X=1\n" + toySwap, toolchain: "ours"}, {name: "b", calc: "X=2\n" + toySwap, toolchain: "ours"}} {
		if err := runwire.Kept.SaveProven(root, p.in(t, root)); err != nil {
			t.Fatal(err)
		}
	}
	conf := config()
	conf.Listings = &runner.Listings{}

	ch, problem := choose(runwire.Kept, git.Adapter{}, noListing{pinned{toolchain: "ours", log: log}}, conf, root, map[string]string{"calc.toy": toySwap})
	defer func() { _ = os.RemoveAll(ch.dir) }()

	if problem != "" || len(ch.units) != 2 || ch.from.Map.Units[0].Test != "green" {
		t.Errorf("units %v, problem %q; want the two of the last green's map", ch.units, problem)
	}
	if got := runs(t, log); !slices.Equal(got, []string{"deps"}) {
		t.Errorf("listings %q, want one", got)
	}
}

// The choice takes the listing the check already made of the edited tree,
// and lists nothing itself (#1834).
func TestChooseTakesTheChecksListing(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // the user cache's root on macOS
	root, log := toyProject(t)
	l := pinned{toolchain: "ours", log: log}
	if err := runwire.Kept.SaveHead(root, built{name: "green", calc: toyCalc, toolchain: "ours", ran: 2}.in(t, root)); err != nil {
		t.Fatal(err)
	}
	if err := runwire.Kept.SaveProven(root, built{name: "a", calc: "X=1\n" + toySwap, toolchain: "ours", idle: 2}.in(t, root)); err != nil {
		t.Fatal(err)
	}
	conf := config()
	conf.Listings = &runner.Listings{}
	edit := map[string]string{"calc.toy": toySwap}
	dir, problem := runner.ShadowWith(git.Adapter{}, root, edit)
	if problem != "" {
		t.Fatal(problem)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	if _, _, _, err := conf.List(dir, l.DepsCommand()); err != nil {
		t.Fatal(err)
	}

	ch, problem := choose(runwire.Kept, git.Adapter{}, l, conf, root, edit)
	defer func() { _ = os.RemoveAll(ch.dir) }()

	if problem != "" {
		t.Error(problem)
	}
	if got := runs(t, log); !slices.Equal(got, []string{"deps"}) {
		t.Errorf("listings %q, want the check's one", got)
	}
}
