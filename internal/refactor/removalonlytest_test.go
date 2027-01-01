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

// A removal's end deletes the only test of the package, which detected a
// mutant of the code that is left. The run's tree has no unit (#2128), but
// the test is deleted, not broken: the mutant is lost.
func TestRemovalStepOfTheOnlyTestLosesItsMutant(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	files := map[string]string{"calc.toy": sinceCalc, "calc_test.toy": sinceAdd}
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
		Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
			{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}}},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	after := judge.State{Result: lang.Green, RemovalTests: true, Units: map[lang.UnitID]bool{}}

	got := judge.OfLost(LostSinceLastGreen(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, headConfig(), root, "calc_test.toy", ". ./calc.toy\n", after))

	if got.Cause != "test-weakened" || !strings.Contains(got.Reason, "calc.toy:2") {
		t.Errorf("got %+v, want test-weakened naming calc.toy:2", got)
	}
}
