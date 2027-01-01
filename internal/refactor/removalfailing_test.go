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

// A unit outside the dirty run joins pass one at a removal's end only if
// it passed at the last green, the run after the edit did not fail it, and
// the tree is green (#1270, roborev 704): test_bad fails on every mutant,
// so it would seem to detect add's mutant that only the deleted test_sub
// detected.
func TestRemovalStepLeavesOutFailingUnits(t *testing.T) {
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	tests := ". ./calc.toy\ntest_bad() {\n\tfalse\n}\ntest_sub() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	content := strings.Replace(tests, "test_sub() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n", "", 1)
	for _, tc := range []struct {
		name   string
		failed bool
		after  judge.State
		cause  string
	}{
		{"failed at the last green", true, judge.State{Result: lang.Green, RemovalTests: true, Units: map[lang.UnitID]bool{}}, "test-weakened"},
		{"failed after", false, judge.State{Result: lang.Green, RemovalTests: true, Units: map[lang.UnitID]bool{{".", "test_bad"}: false}}, "test-weakened"},
		{"red after", false, judge.State{Result: lang.Red, RemovalTests: true, Units: map[lang.UnitID]bool{}}, "todd-error"}, // no test passes after it
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			files := map[string]string{"calc.toy": toyCalc, "calc_test.toy": tests}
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
					{Package: ".", Test: "test_bad", Failed: tc.failed, Ran: []lang.Block{{File: "calc.toy", From: 3, To: 3}}},
					{Package: ".", Test: "test_sub", Ran: []lang.Block{{File: "calc.toy", From: 3, To: 3}}},
				}},
			}); err != nil {
				t.Fatal(err)
			}

			got := judge.OfLost(LostSinceLastGreen(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, headConfig(), root, "calc_test.toy", content, tc.after))

			if got.Cause != tc.cause {
				t.Errorf("got %+v, want %s: only the deleted test_sub detected add's mutant", got, tc.cause)
			}
		})
	}
}
