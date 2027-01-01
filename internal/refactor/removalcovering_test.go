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

// A removal's end on green runs, in pass one, the last green's units the
// dirty run left out (#1270): test_add did not run there, yet it ran add
// at the last green and passes, so it detects add's mutant that the
// deleted test_sub detected.
func TestRemovalStepRunsUnitsOutsideTheDirtyRun(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	content := strings.Replace(toyTests, "test_sub() {\n\t[ \"$(sub 3 2)\" = 1 ]\n}\n", "", 1)
	files := map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests}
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
			{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 3, To: 3}}},
			{Package: ".", Test: "test_sub", Ran: []lang.Block{{File: "calc.toy", From: 3, To: 3}}},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	after := judge.State{Result: lang.Green, RemovalTests: true, Units: map[lang.UnitID]bool{}}

	got := judge.OfLost(LostSinceLastGreen(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, headConfig(), root, "calc_test.toy", content, after))

	if got.Cause != "refactor" {
		t.Errorf("got %+v, want refactor: test_add detects add's mutant", got)
	}
}
