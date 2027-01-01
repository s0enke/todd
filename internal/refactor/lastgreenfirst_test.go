package refactor

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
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

// The edited file's own deny is the verdict: the other test files changed
// since the last green are not judged after it (#1192, roborev 301).
func TestLastGreenEditedFileDenyFirst(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const round = "round() {\n\techo $((($1 + 5) / 10 * 10))\n}\n"
	const keep = "keep() {\n\techo kept\n}\n"
	const a = ". ./keep.toy\ntest_keep() {\n\t[ \"$(keep)\" = kept ]\n}\ntest_noop() {\n\t:\n}\n"
	const b = ". ./round.toy\ntest_round() {\n\t[ \"$(round 14)\" = 10 ]\n}\n"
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
			{Package: ".", Test: "test_keep", Ran: []lang.Block{{File: "keep.toy", From: 2, To: 2}}},
			{Package: ".", Test: "test_noop"},
			{Package: ".", Test: "test_round", Ran: []lang.Block{{File: "round.toy", From: 2, To: 2}}},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(root, "b_test.toy")); err != nil { // amber
		t.Fatal(err)
	}
	c := headConfig()
	none := func(cov lang.CoverageMap) lastGreenRun { // no unit passes after the edit
		return selectionRun{s: mutation.BoundSelection(testruntest.MapOf(cov), toy.Toy{}, c, root, nil, mutation.SelectionFacts{Passing: []lang.UnitID{}}), vcs: git.Adapter{}, broker: runwire.Broker}
	}

	got := judge.OfLost(lostAtLastGreen(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "a_test.toy", ". ./keep.toy\ntest_noop() {\n\t:\n}\n", none))

	if got.Cause != "todd-error" || !strings.Contains(got.Reason, "keep.toy") || strings.Contains(got.Reason, "round.toy") {
		t.Errorf("got %+v, want the edited file's todd-error naming keep.toy only", got)
	}
}
