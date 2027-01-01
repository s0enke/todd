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

// A removal step's mutants meet only the tests that pass after it (#1028):
// a passing test detects add's mutant, so deleting test_sub, which ran add
// at the last green, loses nothing; the same test broken after it would
// fail on every mutant, so it counts for nothing and the mutant is missed.
func TestRemovalStepPassingTests(t *testing.T) {
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	content := strings.Replace(toyTests, "test_sub() {\n\t[ \"$(sub 3 2)\" = 1 ]\n}\n", "", 1)
	for _, tc := range []struct {
		name   string
		after  judge.State
		cause  string
		reason string
	}{
		{"test_add passes after", judge.State{Result: lang.Green, RemovalTests: true, Units: map[lang.UnitID]bool{{".", "test_add"}: true}}, "refactor", ""},
		{"test_add is broken after", judge.State{Result: lang.Red, RemovalTests: true, Units: map[lang.UnitID]bool{{".", "test_add"}: false}}, "todd-error", "calc.toy"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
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

			got := judge.OfLost(LostSinceLastGreen(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, headConfig(), root, "calc_test.toy", content, tc.after))

			if got.Cause != tc.cause || !strings.Contains(got.Reason, tc.reason) {
				t.Errorf("got %+v, want %s naming %q", got, tc.cause, tc.reason)
			}
		})
	}
}
