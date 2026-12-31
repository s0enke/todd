package base

import (
	"errors"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
)

// keptNoSave is a store that gives a nearest map and cannot save the map of
// the last green.
type keptNoSave struct{ testrun.KeptMaps }

func (keptNoSave) Nearest(string, covermap.Tree) (covermap.Taken, bool) {
	return covermap.Taken{}, true
}

func (keptNoSave) SaveLastGreen(string, covermap.Taken) error { return errors.New("the disk is full") }

// A record that moves while its map cannot be saved leaves no map of an
// older tree beside it (Q104, #2080).
func TestRecordedWithoutASavedMapLeavesNoOlderMap(t *testing.T) {
	root, repo := lastGreenIn(t, nil)
	if err := runner.Kept.SaveLastGreen(root, covermap.Taken{TestPackages: []string{"older"}}); err != nil {
		t.Fatal(err)
	}
	was := runner.Kept
	t.Cleanup(func() { runner.Kept = was })
	runner.Kept = keptNoSave{was}

	Recorded(repo, toy.Toy{}, runner.LoadConfig(), root, "calc.toy", add+mul, judge.Allowed("red", judge.State{Result: lang.Green}))

	if r, _ := Load(root); r.Files["calc.toy"] != covermap.FileHash([]byte(add+mul)) {
		t.Fatalf("the record did not move: %v", r)
	}
	if m, ok := runner.Kept.LastGreen(root); ok {
		t.Errorf("the map %+v is beside the new record, want none", m)
	}
}
