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

// A removal's missed mutant is confirmed in the last green's own copy
// (#1033), built only when one is missed. The record here lists a test
// file under calc.toy, a file on disk, so that copy can't be built: a todd-error
// when test_sub's mutant of sub needs it, none when test_sub ran only add,
// which test_add still detects.
func TestRemovalStepLastGreensTree(t *testing.T) {
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	content := strings.Replace(toyTests, "test_sub() {\n\t[ \"$(sub 3 2)\" = 1 ]\n}\n", "", 1)
	for _, tc := range []struct {
		name   string
		subRan int // calc.toy's line test_sub ran at the last green
		cause  string
		reason string
	}{
		{"nothing missed", 3, "refactor", ""},
		{"sub's mutant missed", 6, "todd-error", "tree of the last green"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			files := map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests}
			root := fixture.Committed(t, files)
			record := base.Record{Files: map[string]string{"calc.toy/ghost_test.toy": hash("ghost")}, Contents: map[string]string{hash("ghost"): "ghost"}}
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
					{Package: ".", Test: "test_sub", Ran: []lang.Block{{File: "calc.toy", From: tc.subRan, To: tc.subRan}}},
				}},
			}); err != nil {
				t.Fatal(err)
			}

			got := judge.OfLost(LostSinceLastGreen(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, headConfig(), root, "calc_test.toy", content, judge.State{Result: lang.Green, RemovalTests: true, Units: map[lang.UnitID]bool{{".", "test_add"}: true}}))

			if got.Cause != tc.cause || !strings.Contains(got.Reason, tc.reason) {
				t.Errorf("got %+v, want %s naming %q", got, tc.cause, tc.reason)
			}
		})
	}
}
