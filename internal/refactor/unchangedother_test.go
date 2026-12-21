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

// A test of the last green moved in amber steps into a file new this cycle
// and weakened there is judged when another file's edit brings the tests
// back to the last green's, before the cycle-end gates: through the file it
// left (#1192).
func TestOfGatedJudgesOtherChangedTestFile(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const round = "round() {\n\techo $((($1 + 5) / 10 * 10))\n}\n"
	const keep = "keep() {\n\techo kept\n}\n"
	const a = ". ./round.toy\ntest_other() {\n\t[ \"$(round 25)\" = 30 ]\n}\n"
	const b = ". ./round.toy\n. ./keep.toy\ntest_round() {\n\t[ \"$(round 14)\" = 10 ] && [ \"$(keep)\" = kept ]\n}\ntest_noop() {\n\t:\n}\n"
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	files := map[string]string{"round.toy": round, "keep.toy": keep, "a_test.toy": a, "b_test.toy": b}
	root := fixture.Committed(t, files)
	record := base.Record{Files: map[string]string{}, Contents: map[string]string{}}
	for f, s := range files {
		record.Files[f], record.Contents[hash(s)] = hash(s), s
	}
	if err := base.Save(root, record); err != nil {
		t.Fatal(err)
	}
	tests, err := toy.Toy{}.Tests([]byte(b))
	if err != nil {
		t.Fatal(err)
	}
	if err := Kept.SaveHead(root, covermap.Cache{
		Tree: covermap.Tree{
			Files: map[string]string{"round.toy": hash(round), "keep.toy": hash(keep), "a_test.toy": hash(a), "b_test.toy": hash(b)},
			Tests: map[string]covermap.TestFile{"b_test.toy": {Tests: tests}},
		},
		Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
			{Package: ".", Test: "test_other", Ran: []lang.Block{{File: "round.toy", From: 2, To: 2}}},
			{Package: ".", Test: "test_round", Ran: []lang.Block{{File: "round.toy", From: 2, To: 2}, {File: "keep.toy", From: 2, To: 2}}},
			{Package: ".", Test: "test_noop"},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	// Amber: production changed, a_test.toy broken, and test_round moved to a
	// new file without its keep assertion.
	fixture.WriteFile(t, filepath.Join(root, "round.toy"), round+"half() {\n\techo $(($1 / 2))\n}\n")
	fixture.WriteFile(t, filepath.Join(root, "a_test.toy"), strings.Replace(a, "= 30 ]", "= 99 ]", 1))
	fixture.WriteFile(t, filepath.Join(root, "b_test.toy"), ". ./round.toy\n. ./keep.toy\ntest_noop() {\n\t:\n}\n")
	fixture.WriteFile(t, filepath.Join(root, "moved_test.toy"), ". ./round.toy\ntest_round() {\n\t[ \"$(round 14)\" = 10 ]\n}\n")
	gate := func() judge.Verdict { return judge.Allowed("refactor", judge.State{Result: lang.Green}) }

	got := OfGated(result.Kept, mutation.Kept, Kept, git.Adapter{}, toy.Toy{}, headConfig(), root, "a_test.toy", a, judge.State{Result: lang.Green, TestsBackToLastGreen: true}, gate)

	if got.Cause != "test-weakened" || !strings.Contains(got.Reason, "keep.toy:2") {
		t.Errorf("got %+v, want test-weakened naming keep.toy:2", got)
	}
}
