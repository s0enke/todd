package start

import (
	"maps"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/testruntest"
	"github.com/s0enke/todd/internal/vcs"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// oneMaps is a broker that answers each question with maps.
type oneMaps struct{ maps testrun.Maps }

func (b oneMaps) For(vcs.VCS, lang.Language, runner.Config) testrun.Maps { return b.maps }

// A start asks the broker that it gets for its map, and saves the map and the
// tree of that answer beside the record. No coverage run of its own takes
// place (#2389).
func TestBeforeSavesTheAnswerOfTheBroker(t *testing.T) {
	c := ownCache(t)
	root, repo := vcstest.Committed(t, calc(add))
	answered := &testruntest.Maps{A: testrun.MapA{
		Map:  lang.CoverageMap{Units: []lang.Unit{{Package: ".", Test: "test_answered"}}},
		Tree: covermap.Tree{Files: calc(add).hashes(), Environment: "of the answer"},
	}}
	l := canned{log: filepath.Join(t.TempDir(), "log")}

	got, started, problem := Before(oneMaps{answered}, runwire.Kept, repo, l, c, root)

	units := map[lang.UnitID]bool{{".", "test_answered"}: true}
	if want := (judge.State{Result: lang.Green, Units: units}); !started || problem != "" || !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, started %v, problem %q; want a start with %+v", got, started, problem, want)
	}
	if k := keptOf(root); !k.mapped || !maps.Equal(k.units(), units) || k.cov.Tree.Environment != "of the answer" || !maps.Equal(k.cov.Tree.Files, calc(add).hashes()) {
		t.Errorf("kept the map %+v (%v), want the map and the tree of the answer", k.cov, k.mapped)
	}
	if want := []testrun.MapQ{{Root: root, Unseen: true}}; !reflect.DeepEqual(answered.Asked, want) || l.ran() != 0 {
		t.Errorf("asked %+v with %d coverage runs, want %+v and no run", answered.Asked, l.ran(), want)
	}
}
