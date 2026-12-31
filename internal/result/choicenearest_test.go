package result

import (
	"os"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun"
)

// nearKept is a store that gives its proven maps only as the nearest ones to
// the tree with this calc.toy.
type nearKept struct {
	testrun.KeptMaps
	calc string
}

func (nearKept) Proven(string) []covermap.Taken { return nil }

func (k nearKept) NearestProven(root string, now covermap.Tree) []covermap.Taken {
	if now.Files["calc.toy"] != covermap.FileHash([]byte(k.calc)) {
		return nil
	}
	return k.KeptMaps.NearestProven(root, now)
}

// The choice reads the proven maps nearest to the tree with the edit, as
// those of a project can be many (#2081).
func TestChooseReadsTheNearestProvenMaps(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // the user cache's root on macOS
	root, log := toyProject(t)
	if err := runwire.Kept.SaveHead(root, built{name: "green", calc: toyCalc, toolchain: "ours", ran: 4}.in(t, root)); err != nil {
		t.Fatal(err)
	}
	if err := runwire.Kept.SaveProven(root, built{name: "proven", calc: toySwap, toolchain: "ours"}.in(t, root)); err != nil {
		t.Fatal(err)
	}

	ch, problem := choose(nearKept{runwire.Kept, toySwap}, git.Adapter{}, pinned{toolchain: "ours", log: log}, config(), root, map[string]string{"calc.toy": toySwap})
	defer func() { _ = os.RemoveAll(ch.dir) }()

	if problem != "" {
		t.Fatal(problem)
	}
	if got := ch.from.Map.Units[0].Test; got != "proven" {
		t.Errorf("chose the map of %s, want the nearest proven one", got)
	}
}
