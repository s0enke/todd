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

// A removal step's mutants in a package dir meet only the tests of that
// dir's units that pass after it (#1207): test_add passes in . but fails in
// sub, so in sub's run it would fail on every mutant and seem to detect the
// mutant of sub that the deleted test_sub detected at the last green.
func TestRemovalStepRunsEachDirsPassingUnits(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	subTests := ". ./sub/calc.toy\ntest_add() {\n\tfalse\n}\ntest_other() {\n\ttrue\n}\ntest_sub() {\n\t[ \"$(sub 3 2)\" = 1 ]\n}\n"
	content := strings.Replace(subTests, "test_sub() {\n\t[ \"$(sub 3 2)\" = 1 ]\n}\n", "", 1)
	files := map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests, "sub/calc.toy": toyCalc, "sub/calc_test.toy": subTests}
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
		Map: lang.CoverageMap{Packages: map[string]string{".": ".", "sub": "sub"}, Units: []lang.Unit{
			{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 3, To: 3}}},
			{Package: "sub", Test: "test_sub", Ran: []lang.Block{{File: "sub/calc.toy", From: 6, To: 6}}},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	after := judge.State{Result: lang.Red, RemovalTests: true, Units: map[lang.UnitID]bool{
		{".", "test_add"}: true, {"sub", "test_add"}: false, {"sub", "test_other"}: true,
	}}

	got := judge.OfLost(LostSinceLastGreen(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, headConfig(), root, "sub/calc_test.toy", content, after))

	if got.Cause != "test-weakened" {
		t.Errorf("got %+v, want test-weakened", got)
	}
}
