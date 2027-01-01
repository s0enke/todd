package refactor

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// newFileEdit is toy whose test file edit and diff fail on an empty old
// file, so todd names every test of the package as edited.
type newFileEdit struct{ toy.Toy }

func (k newFileEdit) TestFileDiff(old, new []byte) (lang.TestFileDiff, error) {
	if len(old) == 0 {
		return lang.TestFileDiff{}, errors.New("no package clause")
	}
	return k.Toy.TestFileDiff(old, new)
}

func (k newFileEdit) TestFileEdit(old, new []byte) (lang.TestFileEdit, error) {
	if len(old) == 0 {
		return lang.TestFileEdit{}, errors.New("no package clause")
	}
	return k.Toy.TestFileEdit(old, new)
}

// A test file that was not at the last green is judged against the one on
// disk (#1186): nothing in it was green, so nothing in it can be weakened
// against the last green, and its steps were judged one by one. An edit
// that leaves it as it is names no test, not every test of its package,
// so no mutant needs a passing test to detect it.
func TestLastGreenNewFileComparesDisk(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const round = "round() {\n\techo $((($1 + 5) / 10 * 10))\n}\n"
	const test = ". ./round.toy\ntest_round() {\n\t[ \"$(round 14)\" = 10 ]\n}\n"
	const added = ". ./round.toy\ntest_new() {\n\t[ \"$(round 15)\" = 20 ]\n}\n"
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	files := map[string]string{"round.toy": round, "round_test.toy": test}
	root := fixture.Committed(t, files)
	record := base.Record{Files: map[string]string{}, Contents: map[string]string{}}
	for f, s := range files {
		record.Files[f], record.Contents[hash(s)] = hash(s), s
	}
	if err := base.Save(root, record); err != nil {
		t.Fatal(err)
	}
	if err := runwire.Kept.SaveHead(root, covermap.Taken{
		Tree: covermap.Tree{Files: map[string]string{"round.toy": hash(round), "round_test.toy": hash(test)}},
		Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
			{Package: ".", Test: "test_round", Ran: []lang.Block{{File: "round.toy", From: 2, To: 2}}},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "new_test.toy"), []byte(added), 0o644); err != nil {
		t.Fatal(err)
	}
	c := headConfig()
	none := func(cov lang.CoverageMap) lastGreenRun { // no unit passes after the edit
		return selectionRun{s: mutation.BoundSelection(testruntest.MapOf(cov), newFileEdit{}, c, root, nil, mutation.SelectionFacts{Passing: []lang.UnitID{}}), vcs: git.Adapter{}, broker: runwire.Broker}
	}

	got := judge.OfLost(lostAtLastGreen(runwire.Broker, runwire.Kept, git.Adapter{}, newFileEdit{}, c, root, "new_test.toy", added, none))

	if got.Cause != "refactor" {
		t.Errorf("got %+v, want refactor", got)
	}
}
