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

// Pass two of a removal step meets only the tests that pass after it
// (#1028): test_e2e, broken, fails on add's mutant as without it, so it
// detects nothing, and deleting test_add, which detected it at the last
// green, loses it.
func TestRemovalStepPassTwoBrokenTest(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	broken := ". ./calc.toy\ntest_e2e() {\n\t[ \"$(add 2 3)\" = 6 ]\n}\n"
	files := map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests, "e2e/e2e_test.toy": broken}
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
			{Package: "e2e", Test: "test_e2e"},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	content := strings.Replace(toyTests, "test_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n", "", 1)
	after := judge.State{Result: lang.Red, RemovalTests: true, Units: map[lang.UnitID]bool{{".", "test_sub"}: true, {"e2e", "test_e2e"}: false}}

	got := judge.OfLost(LostSinceLastGreen(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, headConfig(), root, "calc_test.toy", content, after))

	if got.Cause != "test-weakened" || !strings.Contains(got.Reason, "calc.toy:3") {
		t.Errorf("got %+v, want test-weakened naming calc.toy:3", got)
	}
}
