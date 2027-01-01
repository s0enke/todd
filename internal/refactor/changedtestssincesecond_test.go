package refactor

import (
	"crypto/sha256"
	"encoding/hex"
	"maps"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

const (
	twoAddTest       = ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	twoAddTestStrong = ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ] && [ \"$(add 4 3)\" = 7 ]\n}\n"
	twoSubTest       = ". ./calc.toy\ntest_sub() {\n\t[ \"$(sub 3 2)\" = 1 ]\n}\n"
	twoSubTestWeak   = ". ./calc.toy\ntest_sub() {\n\tsub 3 2\n}\n"
)

// twoFilesRoot is a repo whose last green, record and map, holds sinceCalc
// and two test files whose tests ran it: a_test.toy ran add, b_test.toy sub.
func twoFilesRoot(t *testing.T) string {
	t.Helper()
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	files := map[string]string{"calc.toy": sinceCalc, "a_test.toy": twoAddTest, "b_test.toy": twoSubTest}
	root := fixture.Committed(t, maps.Clone(files))
	record := base.Record{Files: map[string]string{}, Contents: map[string]string{}}
	tree := covermap.Tree{Files: map[string]string{}, Tests: map[string]covermap.TestFile{}}
	for f, s := range files {
		record.Files[f], record.Contents[hash(s)], tree.Files[f] = hash(s), s, hash(s)
		if f == "calc.toy" {
			continue
		}
		tests, err := toy.Toy{}.Tests([]byte(s))
		if err != nil {
			t.Fatal(err)
		}
		tree.Tests[f] = covermap.TestFile{Tests: tests}
	}
	if err := base.Save(root, record); err != nil {
		t.Fatal(err)
	}
	if err := runwire.Kept.SaveHead(root, covermap.Taken{Tree: tree, Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}}},
		{Package: ".", Test: "test_sub", Ran: []lang.Block{{File: "calc.toy", From: 5, To: 5}}},
	}}}); err != nil {
		t.Fatal(err)
	}
	return root
}

// Each changed test file is judged on its own (#1799): the first keeps its
// checks, the second lost its one check of sub, which denies with the
// second file's mutant alone.
func TestChangedTestsSinceDeniesWeakenedSecondFile(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := twoFilesRoot(t)
	fixture.WriteFile(t, filepath.Join(root, "a_test.toy"), twoAddTestStrong)
	fixture.WriteFile(t, filepath.Join(root, "b_test.toy"), twoSubTestWeak)

	got := judge.OfLost(LostBeforeMove(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, headConfig(), root, "calc.toy", sinceCalc))

	want := "after this test edit the tests no longer detect calc.toy:5 statement/remove (confirmed alone): keep the checks that detected these mutants (the tests changed since the last green, in a_test.toy, b_test.toy): put the tests back there, or go back to the last commit for the production code too"
	if got.Cause != "test-weakened" || got.Reason != want {
		t.Errorf("got %s: %s\nwant test-weakened: %s", got.Cause, got.Reason, want)
	}
}
