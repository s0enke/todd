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
	"github.com/s0enke/todd/internal/runwire"
)

// A test file that was not at the last green holds nothing that can be
// weakened against the last green (#1187), but the other test files
// changed since the last green are still judged (#1192): here test_round,
// weakened in amber on keep.toy, which this edit leaves alone. Its edit is
// read against an empty file, where the fake gives no diff: all of the
// package's tests, so more runs and the same verdict (roborev 322).
// TestOfGatedJudgesOtherChangedTestFile pins the other files' path alone.
func TestOfGatedLeavesNewTestFileToTheGate(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const round = "round() {\n\techo $((($1 + 5) / 10 * 10))\n}\n"
	const keep = "keep() {\n\techo kept\n}\n"
	const test = ". ./round.toy\n. ./keep.toy\ntest_round() {\n\t[ \"$(round 14)\" = 10 ] && [ \"$(keep)\" = kept ]\n}\n"
	const added = ". ./round.toy\ntest_new() {\n\t[ \"$(round 15)\" = 20 ]\n}\n"
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	files := map[string]string{"round.toy": round, "keep.toy": keep, "round_test.toy": test}
	root := fixture.Committed(t, files)
	record := base.Record{Files: map[string]string{}, Contents: map[string]string{}}
	for f, s := range files {
		record.Files[f], record.Contents[hash(s)] = hash(s), s
	}
	if err := base.Save(root, record); err != nil {
		t.Fatal(err)
	}
	tests, err := newFileEdit{}.Tests([]byte(test))
	if err != nil {
		t.Fatal(err)
	}
	if err := runwire.Kept.SaveHead(root, covermap.Taken{
		Tree: covermap.Tree{
			Files: map[string]string{"round.toy": hash(round), "keep.toy": hash(keep), "round_test.toy": hash(test)},
			Tests: map[string]covermap.TestFile{"round_test.toy": {Tests: tests}},
		},
		Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
			{Package: ".", Test: "test_round", Ran: []lang.Block{{File: "round.toy", From: 2, To: 2}, {File: "keep.toy", From: 2, To: 2}}},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "round.toy"), round+"half() {\n\techo $(($1 / 2))\n}\n")                       // production changed since the last green
	fixture.WriteFile(t, filepath.Join(root, "round_test.toy"), strings.Replace(test, " && [ \"$(keep)\" = kept ]", "", 1)) // weakened in amber, not this edit's
	fixture.WriteFile(t, filepath.Join(root, "new_test.toy"), strings.Replace(added, "= 20 ]", "= 99 ]", 1))                // a red tree before the edit
	gate := func() judge.Verdict { return judge.Denied("over-implemented", "the gate ran") }

	got := OfGated(runwire.Broker, runwire.Kept, git.Adapter{}, newFileEdit{}, headConfig(), root, "new_test.toy", added, judge.State{Result: lang.Green, TestsBackToLastGreen: true}, gate)

	if got.Cause != "test-weakened" || !strings.Contains(got.Reason, "keep.toy:2") {
		t.Errorf("got %+v, want test-weakened naming keep.toy:2", got)
	}
}
