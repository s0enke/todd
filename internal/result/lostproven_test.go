package result

import (
	"path/filepath"
	"slices"
	"testing"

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
	conf.Metrics = filepath.Join(t.TempDir(), "metrics")

	_, _, _ = coverageRun(git.Adapter{}, l, conf, root, map[string]string{"calc.toy": toySwap}, nil)

	want := provenRow{Msg: "proven map", Gate: "open", LastGreen: 3, Asked: 3, Ran: 2, Why: "unrun"}
	if got := provenRows(t, conf.Metrics); !slices.Equal(got, []provenRow{want}) {
		t.Errorf("log %+v, want %+v", got, want)
	}
	if got := runwire.Kept.Proven(root); len(got) != 0 {
		t.Errorf("%d proven maps, want none", len(got))
	}
}
