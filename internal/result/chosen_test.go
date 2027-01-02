package result

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runwire"
)

// chosenToy is pinned whose coverage run prints cov, and whose package
// listing notes its calc.toy in log.
type chosenToy struct {
	pinned
	cov string
}

func (k chosenToy) Units(time.Duration, []lang.Unit) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"printf", "%s", k.cov}}
}

func (k chosenToy) DepsCommand() []string {
	return []string{"sh", "-c", `cat calc.toy >> "$1"`, "sh", k.log}
}

// The run and the save after a choice take its map and its copy (#1768): if
// another session edits the project and moves the last green in between, the
// saved proven map has the tree of the choice, the results of the run and,
// for the units not affected, those of the chosen map. It has none of the
// other tree or the moved last green.
func TestChosenRunKeepsTheChoicesMapAndTree(t *testing.T) {
	root, log := toyProject(t)
	l := chosenToy{pinned{toolchain: "ours", log: log}, "pass failed_0\n"}
	if err := runwire.Kept.SaveHead(root, built{name: "green", calc: toyCalc, toolchain: "ours", ran: 5}.in(t, root)); err != nil {
		t.Fatal(err)
	}
	if err := runwire.Kept.SaveProven(root, built{name: "proven", calc: toySub, toolchain: "ours", failed: 1, idle: 1}.in(t, root)); err != nil {
		t.Fatal(err)
	}
	conf := config()
	heard := hear(&conf)
	edit := map[string]string{"calc.toy": toySwap}
	ch, problem := choose(runwire.Kept, git.Adapter{}, l, conf, root, edit)
	if problem != "" {
		t.Fatal(problem)
	}
	defer func() { _ = os.RemoveAll(ch.dir) }()
	if err := os.WriteFile(filepath.Join(root, "more.toy"), []byte("Y=1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := runwire.Kept.SaveHead(root, built{name: "moved", calc: toyCalc, toolchain: "ours", idle: 3}.in(t, root)); err != nil {
		t.Fatal(err)
	}

	ran, timedOut, problem := chosenRun(runwire.Kept, git.Adapter{}, l, conf, root, edit, ch)

	if len(ran) != 1 || timedOut || problem != "" {
		t.Errorf("ran %v, timed out %v, problem %q; want the run's one unit", ran, timedOut, problem)
	}
	want := []domainevent.ProvenMapDecided{{Gate: "open", Asked: 1, LastGreenUnits: 6, Ran: 1, Saved: true}}
	if got := eventsOf[domainevent.ProvenMapDecided](heard); !slices.Equal(got, want) {
		t.Errorf("heard %+v, want %+v", got, want)
	}
	proven := runwire.Kept.Proven(root)
	if len(proven) != 2 {
		t.Fatalf("%d proven maps, want the one chosen and the new one", len(proven))
	}
	if files := proven[0].Tree.Files; files["calc.toy"] != covermap.FileHash([]byte(toySwap)) || files["more.toy"] != "" {
		t.Errorf("the saved map is of the files %v, want those of the choice", files)
	}
	units := map[string]bool{}
	for _, u := range proven[0].Map.Units {
		units[u.Test] = u.Failed
	}
	if want := map[string]bool{"proven": false, "failed_0": false, "idle_0": false}; !maps.Equal(units, want) {
		t.Errorf("units (failed) %v, want %v", units, want)
	}
	if listed, _ := os.ReadFile(log); string(listed) != toySwap+toySwap { // for the kept map and for the proven one
		t.Errorf("listed the packages of %q, want two listings of the choice's copy", listed)
	}
}
