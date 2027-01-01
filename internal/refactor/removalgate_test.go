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

// Every step of a removal's test deletions is judged against the last
// green (#1028), not the tree before the edit, where a broken test fails
// and so tells nothing: the end on red as on amber, and a step that
// leaves the tests red. The check's allow is a refactor in both cases: judge
// makes it red for a step that leaves the tests red (#1340).
func TestRemovalStepAgainstLastGreen(t *testing.T) {
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	content := strings.Replace(toyTests, "test_sub() {\n\t[ \"$(sub 3 2)\" = 1 ]\n}\n", "", 1)
	for _, tc := range []struct {
		name    string
		after   lang.Result
		mapped  bool // a map of the last green
		verdict string
		cause   string
	}{
		{"the end on red, no map of the last green", lang.Green, false, "deny", "todd-error"},
		{"a step that stays red, no map of the last green", lang.Red, false, "deny", "todd-error"},
		{"a step that stays red, nothing lost", lang.Red, true, "allow", "refactor"},
		{"the end on red, nothing lost", lang.Green, true, "allow", "refactor"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			files := map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests}
			root := fixture.Committed(t, files)
			if tc.mapped {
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
						{Package: ".", Test: "test_sub"},
					}},
				}); err != nil {
					t.Fatal(err)
				}
			}

			got := judge.OfLost(LostSinceLastGreen(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, headConfig(), root, "calc_test.toy", content, judge.State{Result: tc.after, RemovalTests: true}))

			if got.Verdict != tc.verdict || got.Cause != tc.cause || tc.cause == "todd-error" && !strings.Contains(got.Reason, "map of the last green") {
				t.Errorf("got %+v, want %s %s", got, tc.verdict, tc.cause)
			}
		})
	}
}
