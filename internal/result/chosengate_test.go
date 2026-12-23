package result

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// The run takes the choice's gate and its package listing (#1768): one unit
// is no wide run of a last green of 100, but the choice's answer against the
// last green was wide. So the run saves a proven map, with the listing the
// choice made and no second one.
func TestChosenRunTakesTheChoicesGateAndListing(t *testing.T) {
	root, log := toyProject(t)
	l := chosenToy{pinned{toolchain: "ours", log: log}, "pass test_add\n"}
	conf := config()
	conf.Metrics = filepath.Join(t.TempDir(), "metrics")
	dir, problem := runner.ShadowWith(git.Adapter{}, root, nil)
	if problem != "" {
		t.Fatal(problem)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	listed := 0
	ch := choice{units: []lang.Unit{{Package: ".", Test: "test_add"}}, lastGreen: 100, wide: true, dir: dir, list: func() ([]byte, error) {
		listed++
		return nil, nil
	}}

	_, _, problem = chosenRun(git.Adapter{}, l, conf, root, nil, ch)

	if problem != "" {
		t.Error(problem)
	}
	want := []provenRow{{Msg: "proven map", Gate: "open", Asked: 1, LastGreen: 100, Ran: 1, Saved: true}}
	if got := provenRows(t, conf.Metrics); !slices.Equal(got, want) {
		t.Errorf("log %+v, want %+v", got, want)
	}
	if again, _ := os.ReadFile(log); listed != 1 || len(again) != 0 {
		t.Errorf("took the choice's listing %d times, and listed again %q; want it once and no other", listed, again)
	}
}
