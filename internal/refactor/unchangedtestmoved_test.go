package refactor

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/result"
)

// A green test edit moves the record and leaves the map (base.TestEdited),
// so the last green's map may hold an older test file than the record,
// here two_test.toy, as it is on disk: its production lines are still the
// last green's, and a test changed since then is judged on them (#1187),
// not a todd-error.
func TestOfGatedJudgesOnMapOfOlderTestFile(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const round = "round() {\n\techo $((($1 + 5) / 10 * 10))\n}\n"
	const keep = "keep() {\n\techo kept\n}\n"
	const test = ". ./round.toy\n. ./keep.toy\ntest_round() {\n\t[ \"$(round 14)\" = 10 ] && [ \"$(keep)\" = kept ]\n}\ntest_other() {\n\t[ \"$(round 25)\" = 30 ]\n}\n"
	const two = ". ./round.toy\ntest_two() {\n\t[ \"$(round 35)\" = 40 ]\n}\n"
	weakened := strings.Replace(test, " && [ \"$(keep)\" = kept ]", "", 1)
	broken := strings.Replace(weakened, "= 30 ]", "= 99 ]", 1)
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	files := map[string]string{"round.toy": round, "keep.toy": keep, "round_test.toy": test, "two_test.toy": two}
	root := fixture.Committed(t, files)
	record := base.Record{Files: map[string]string{}, Contents: map[string]string{}}
	for f, s := range files {
		record.Files[f], record.Contents[hash(s)] = hash(s), s
	}
	if err := base.Save(root, record); err != nil {
		t.Fatal(err)
	}
	tests, err := toy.Toy{}.Tests([]byte(test))
	if err != nil {
		t.Fatal(err)
	}
	if err := Kept.SaveHead(root, covermap.Cache{
		Tree: covermap.Tree{
			Files: map[string]string{"round.toy": hash(round), "keep.toy": hash(keep), "round_test.toy": hash(test), "two_test.toy": hash("an older two_test.toy")},
			Tests: map[string]covermap.TestFile{"round_test.toy": {Tests: tests}},
		},
		Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
			{Package: ".", Test: "test_round", Ran: []lang.Block{{File: "round.toy", From: 2, To: 2}, {File: "keep.toy", From: 2, To: 2}}},
			{Package: ".", Test: "test_other", Ran: []lang.Block{{File: "round.toy", From: 2, To: 2}}},
			{Package: ".", Test: "test_two", Ran: []lang.Block{{File: "round.toy", From: 2, To: 2}, {File: "two_test.toy", From: 3, To: 3}}},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "round.toy"), round+"half() {\n\techo $(($1 / 2))\n}\n") // production changed since the last green
	fixture.WriteFile(t, filepath.Join(root, "round_test.toy"), broken)                               // a red tree before the edit
	gate := func() judge.Verdict { return judge.Allowed("refactor", judge.State{Result: lang.Green}) }

	got := OfGated(result.Kept, mutation.Kept, Kept, git.Adapter{}, toy.Toy{}, headConfig(), root, "round_test.toy", weakened, judge.State{Result: lang.Green, TestsBackToLastGreen: true}, gate)

	if got.Cause != "test-weakened" || !strings.Contains(got.Reason, "keep.toy:2") {
		t.Errorf("got %+v, want test-weakened naming keep.toy:2", got)
	}
}
