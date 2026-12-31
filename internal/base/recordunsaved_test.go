package base

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A record that cannot be saved did not move: the map beside it stays, as a
// map of the edited tree would mark test packages for the old record (Q104,
// #2080).
func TestRecordedKeepsTheMapOfARecordThatDidNotMove(t *testing.T) {
	root, repo := lastGreenIn(t, nil)
	if err := runwire.Kept.SaveLastGreen(root, covermap.Taken{TestPackages: []string{"own"}}); err != nil {
		t.Fatal(err)
	}
	path, err := cachedir.Path(root, recordFile)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(path); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(path, "in the way"), 0o755); err != nil { // no file can take a directory's place
		t.Fatal(err)
	}

	Recorded(runwire.Kept, repo, toy.Toy{}, runner.LoadConfig(), root, "calc.toy", add+mul, judge.Allowed("red", judge.State{Result: lang.Green}))

	if m, ok := runwire.Kept.LastGreen(root); !ok || !slices.Equal(m.TestPackages, []string{"own"}) {
		t.Errorf("the map %+v (%v) is beside the record, want the one that was there", m, ok)
	}
}
