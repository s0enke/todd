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

// A test file of the last green that is there but can't be read is no
// deleted one: todd names all of its package's tests, never fewer (Q101,
// #1192, roborev 305).
func TestLastGreenUnreadableTestFileIsNotDeleted(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const round = "round() {\n\techo $((($1 + 5) / 10 * 10))\n}\n"
	const a = ". ./round.toy\ntest_other() {\n\t[ \"$(round 25)\" = 30 ]\n}\n"
	const b = "test_idle() {\n\t:\n}\n"
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	files := map[string]string{"round.toy": round, "a_test.toy": a, "b_test.toy": b}
	root := fixture.Committed(t, files)
	record := base.Record{Files: map[string]string{}, Contents: map[string]string{}}
	for f, s := range files {
		record.Files[f], record.Contents[hash(s)] = hash(s), s
	}
	if err := base.Save(root, record); err != nil {
		t.Fatal(err)
	}
	if err := runwire.Kept.SaveHead(root, covermap.Taken{
		Tree: covermap.Tree{Files: map[string]string{"round.toy": hash(round), "a_test.toy": hash(a), "b_test.toy": hash(b)}},
		Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
			{Package: ".", Test: "test_other", Ran: []lang.Block{{File: "round.toy", From: 2, To: 2}}},
			{Package: ".", Test: "test_idle"},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(root, "b_test.toy")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "b_test.toy"), 0o755); err != nil { // there, unreadable as a file
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "a_test.toy"), strings.Replace(a, "= 30 ]", "= 99 ]", 1))
	c := headConfig()
	none := func(cov lang.CoverageMap) lastGreenRun { // no unit passes after the edit
		return selectionRun{s: mutation.BoundSelection(testruntest.MapOf(cov), toy.Toy{}, c, root, nil, mutation.SelectionFacts{Passing: []lang.UnitID{}}), vcs: git.Adapter{}, broker: runwire.Broker}
	}

	got := judge.OfLost(lostAtLastGreen(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "a_test.toy", a, none))

	if got.Cause != "todd-error" || !strings.Contains(got.Reason, "round.toy") {
		t.Errorf("got %+v, want todd-error naming round.toy", got)
	}
}
