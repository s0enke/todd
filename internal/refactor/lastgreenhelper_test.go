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

// A test file of the last green deleted in amber steps whose deletion the
// language reads names what that edit reaches, a helper's users in other
// files too, not only its own tests (#1192, roborev 305).
func TestLastGreenDeletedTestFileReachesHelperUsers(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const round = "round() {\n\techo $((($1 + 5) / 10 * 10))\n}\n"
	const a = "test_noop() {\n\t:\n}\n"
	const b = "check() {\n\t[ \"$1\" = \"$2\" ]\n}\ntest_b() {\n\t:\n}\n"
	const c = ". ./round.toy\ntest_c() {\n\tcheck \"$(round 25)\" 30\n}\n"
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	files := map[string]string{"round.toy": round, "a_test.toy": a, "b_test.toy": b, "c_test.toy": c}
	root := fixture.Committed(t, files)
	record := base.Record{Files: map[string]string{}, Contents: map[string]string{}}
	for f, s := range files {
		record.Files[f], record.Contents[hash(s)] = hash(s), s
	}
	if err := base.Save(root, record); err != nil {
		t.Fatal(err)
	}
	if err := runwire.Kept.SaveHead(root, covermap.Taken{
		Tree: covermap.Tree{Files: map[string]string{"round.toy": hash(round), "a_test.toy": hash(a), "b_test.toy": hash(b), "c_test.toy": hash(c)}},
		Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
			{Package: ".", Test: "test_noop"},
			{Package: ".", Test: "test_b"},
			{Package: ".", Test: "test_c", Ran: []lang.Block{{File: "round.toy", From: 2, To: 2}, {File: "b_test.toy", From: 2, To: 2}}},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(root, "b_test.toy")); err != nil { // amber
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "a_test.toy"), "test_noop() {\n\tfalse\n}\n")
	cfg := headConfig()
	none := func(cov lang.CoverageMap) lastGreenRun { // no unit passes after the edit
		return selectionRun{s: mutation.BoundSelection(testruntest.MapOf(cov), toy.Toy{}, cfg, root, nil, mutation.SelectionFacts{Passing: []lang.UnitID{}}), vcs: git.Adapter{}, broker: runwire.Broker}
	}

	got := judge.OfLost(lostAtLastGreen(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, cfg, root, "a_test.toy", a, none))

	if got.Cause != "todd-error" || !strings.Contains(got.Reason, "round.toy") {
		t.Errorf("got %+v, want todd-error naming round.toy", got)
	}
}
