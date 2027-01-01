package refactor

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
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

// A removal step's mutant that its package's tests miss after it meets
// the other packages' tests that pass after it, as pass two (#1028):
// test_e2e still detects add's mutant, so deleting test_add loses nothing.
func TestRemovalStepPassTwo(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	// Toy runs each test from the root (toyE2E is for canned runs).
	e2e := ". ./calc.toy\ntest_e2e() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	files := map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests, "e2e/e2e_test.toy": e2e}
	root := fixture.Committed(t, files)
	record := base.Record{Files: map[string]string{}, Contents: map[string]string{}}
	for f, s := range files {
		record.Files[f], record.Contents[hash(s)] = hash(s), s
	}
	if err := base.Save(root, record); err != nil {
		t.Fatal(err)
	}
	if err := runwire.Kept.SaveHead(root, covermap.Taken{
		Tree: covermap.Tree{Files: record.Files},
		Map: lang.CoverageMap{Packages: map[string]string{".": ".", "e2e": "e2e"}, Units: []lang.Unit{
			{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 3, To: 3}}},
			{Package: ".", Test: "test_sub", Ran: []lang.Block{{File: "calc.toy", From: 6, To: 6}}},
			{Package: "e2e", Test: "test_e2e", Ran: []lang.Block{{File: "calc.toy", From: 3, To: 3}}},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	content := strings.Replace(toyTests, "test_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n", "", 1)
	after := judge.State{Result: lang.Green, RemovalTests: true, Units: map[lang.UnitID]bool{{".", "test_sub"}: true, {"e2e", "test_e2e"}: true}}

	got := judge.OfLost(LostSinceLastGreen(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, headConfig(), root, "calc_test.toy", content, after))

	if got.Cause != "refactor" {
		t.Errorf("got %+v, want refactor: test_e2e detects add's mutant", got)
	}
}
