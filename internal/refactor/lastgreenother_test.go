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
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// A test of the last green moved in amber steps into a file new this cycle
// and weakened there is judged when another file's edit brings the tests
// back: through the file it left, which still names it at the last green
// (#1192). The edited file sorts before it.
func TestLastGreenJudgesOtherChangedTestFile(t *testing.T) {
	got := judgedWithMovedTest(t, "moved_test.toy")

	if got.Cause != "test-weakened" || !strings.Contains(got.Reason, "keep.toy:2") {
		t.Errorf("got %+v, want test-weakened naming keep.toy:2", got)
	}
}

// judgedWithMovedTest is the verdict on a_test.toy's edit back to the last
// green, after test_round left b_test.toy for the new file moved without
// its keep assertion.
func judgedWithMovedTest(t *testing.T, moved string) judge.Verdict {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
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
	if err := runwire.Kept.SaveHead(root, covermap.Taken{
		Tree: covermap.Tree{Files: map[string]string{"round.toy": hash(round), "keep.toy": hash(keep), "a_test.toy": hash(a), "b_test.toy": hash(b)}},
		Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
			{Package: ".", Test: "test_other", Ran: []lang.Block{{File: "round.toy", From: 2, To: 2}}},
			{Package: ".", Test: "test_round", Ran: []lang.Block{{File: "round.toy", From: 2, To: 2}, {File: "keep.toy", From: 2, To: 2}}},
			{Package: ".", Test: "test_noop"},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	// Red: test_other in a_test.toy fails its assertion, and test_round moved
	// to a new file without its keep assertion.
	fixture.WriteFile(t, filepath.Join(root, "a_test.toy"), strings.Replace(a, "= 30 ]", "= 99 ]", 1))
	fixture.WriteFile(t, filepath.Join(root, "b_test.toy"), ". ./round.toy\n. ./keep.toy\ntest_noop() {\n\t:\n}\n")
	fixture.WriteFile(t, filepath.Join(root, moved), ". ./round.toy\ntest_round() {\n\t[ \"$(round 14)\" = 10 ]\n}\n")
	c := headConfig()
	every := func(cov lang.CoverageMap) lastGreenRun { // every unit may run
		return selectionRun{s: mutation.BoundSelection(testruntest.MapOf(cov), toy.Toy{}, c, root, nil, mutation.SelectionFacts{}), vcs: git.Adapter{}, broker: runwire.Broker}
	}

	return judge.OfLost(lostAtLastGreen(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "a_test.toy", a, every))
}
