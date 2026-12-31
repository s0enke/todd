package base

import (
	"errors"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
)

// keptNoLock is a store that cannot take the lock of its maps: it gives none
// and keeps none (#2080).
type keptNoLock struct{ testrun.KeptMaps }

func (keptNoLock) Latest(string) (covermap.Taken, bool) { return covermap.Taken{}, false }

func (keptNoLock) Nearest(string, covermap.Tree) (covermap.Taken, bool) {
	return covermap.Taken{}, false
}

func (keptNoLock) Of(string, covermap.Tree) (covermap.Taken, bool) { return covermap.Taken{}, false }

func (keptNoLock) Save(string, covermap.Taken) error { return errors.New("no lock") }

// The map of the last green is the one that the run answered, also when the
// store could not keep it: an empty map would decide a verdict (#2080).
func TestLastGreenMappedWithoutTheLockIsTheMapOfItsRun(t *testing.T) {
	root, repo := lastGreenIn(t, nil)
	was := runner.Kept
	t.Cleanup(func() { runner.Kept = was })
	runner.Kept = keptNoLock{was}

	if problem := LastGreenMapped(runner.Kept, repo, toy.Toy{}, runner.LoadConfig(), root); problem != "" {
		t.Fatal(problem)
	}

	m, ok := runner.Kept.LastGreen(root)
	if !ok || len(m.Map.Units) != 1 || m.Map.Units[0].Test != "test_add" || m.Tree.Files["calc.toy"] == "" {
		t.Errorf("the map of the last green %+v (%v), want test_add's of the tree with calc.toy", m, ok)
	}
}
