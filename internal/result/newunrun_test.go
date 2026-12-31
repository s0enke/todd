package result

import (
	"path/filepath"
	"slices"
	"testing"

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
	conf.Metrics = filepath.Join(t.TempDir(), "metrics")

	_, _, _ = coverageRun(git.Adapter{}, l, conf, root, nil, []lang.Unit{add, {Package: ".", Test: "test_new"}})

	want := []provenRow{{Msg: "proven map", Gate: "open", Asked: 2, LastGreen: 1, Ran: 1, Why: "unrun"}}
	if got := provenRows(t, conf.Metrics); !slices.Equal(got, want) {
		t.Errorf("log %+v, want %+v", got, want)
	}
	if got := len(runwire.Kept.Proven(root)); got != 0 {
		t.Errorf("%d proven maps, want none", got)
	}
}
