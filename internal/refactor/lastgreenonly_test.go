package refactor

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/runport/cached"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/mutation"
)

// changedEditErrs is toy whose test file edit fails on any change, so
// todd names every test of the package as edited.
type changedEditErrs struct{ toy.Toy }

func (k changedEditErrs) TestFileEdit(old, new []byte) (lang.TestFileEdit, error) {
	if !bytes.Equal(old, new) {
		return lang.TestFileEdit{}, errors.New("unreadable")
	}
	return k.Toy.TestFileEdit(old, new)
}

// The way back to green judges no other file when no other test file of
// the last green changed (#1192): a changed production file and a test
// file new since then are no test edits to judge.
func TestLastGreenJudgesOnlyOtherTestFilesOfLastGreen(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const round = "round() {\n\techo $((($1 + 5) / 10 * 10))\n}\n"
	const was = round + "half() {\n\techo $(($1 / 2))\n}\n"
	const test = ". ./round.toy\ntest_round() {\n\t[ \"$(round 14)\" = 10 ]\n}\n"
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	files := map[string]string{"round.toy": was, "a_test.toy": test}
	root := fixture.Committed(t, files)
	record := base.Record{Files: map[string]string{}, Contents: map[string]string{}}
	for f, s := range files {
		record.Files[f], record.Contents[hash(s)] = hash(s), s
	}
	if err := base.Save(root, record); err != nil {
		t.Fatal(err)
	}
	if err := cached.SaveHead(root, covermap.Cache{
		Tree: covermap.Tree{Files: map[string]string{"round.toy": hash(was), "a_test.toy": hash(test)}},
		Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
			{Package: ".", Test: "test_round", Ran: []lang.Block{{File: "round.toy", From: 2, To: 2}}},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "round.toy"), round) // half deleted
	fixture.WriteFile(t, filepath.Join(root, "a_test.toy"), ". ./round.toy\n")
	fixture.WriteFile(t, filepath.Join(root, "new_test.toy"), ". ./round.toy\ntest_new() {\n\t[ \"$(round 15)\" = 20 ]\n}\n")
	c := headConfig()
	none := func(cov lang.CoverageMap) lastGreenRun { // no unit passes after the edit
		return selectionRun{mutation.NewSelection(changedEditErrs{}, c, root, mutation.SelectionFacts{Map: cov, Passing: []lang.UnitID{}})}
	}

	got := lastGreenRunBy(git.Adapter{}, changedEditErrs{}, c, root, "a_test.toy", test, none)

	if got.Cause != "refactor" {
		t.Errorf("got %+v, want refactor", got)
	}
}
