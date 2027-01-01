package refactor

import (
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

// A green test edit gave test_round its keep assertion: the record moved,
// the map stayed (#1197). An amber step took the assertion back, and the
// edit of another file brings the tests back to green. The weakening is
// judged on what test_round ran at the last green, keep.toy included, not
// on the older map's smaller coverage of it.
func TestLastGreenJudgesATestStrengthenedSinceTheMap(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const round = "round() {\n\techo $((($1 + 5) / 10 * 10))\n}\n"
	const keep = "keep() {\n\techo kept\n}\n"
	const other = ". ./round.toy\ntest_other() {\n\t[ \"$(round 25)\" = 30 ]\n}\n"
	const strengthened = ". ./round.toy\n. ./keep.toy\ntest_round() {\n\t[ \"$(round 14)\" = 10 ] && [ \"$(keep)\" = kept ]\n}\n"
	weak := strings.Replace(strengthened, " && [ \"$(keep)\" = kept ]", "", 1)
	files := map[string]string{"round.toy": round, "keep.toy": keep, "a_test.toy": other, "b_test.toy": strengthened}
	root := fixture.Committed(t, files)
	last, _ := base.Next(toy.Toy{}, base.Record{}, files, base.Step{Allowed: true, Green: true, Judged: true})
	if err := base.Save(root, last); err != nil {
		t.Fatal(err)
	}
	mapped := covermap.Tree{Files: map[string]string{}, Tests: map[string]covermap.TestFile{}}
	for f, s := range map[string]string{"round.toy": round, "keep.toy": keep, "a_test.toy": other, "b_test.toy": weak} {
		mapped.Files[f] = covermap.FileHash([]byte(s))
		if toy.Toy.Classify(toy.Toy{}, f) == lang.Test {
			tests, err := toy.Toy{}.Tests([]byte(s))
			if err != nil {
				t.Fatal(err)
			}
			mapped.Tests[f] = covermap.TestFile{Tests: tests}
		}
	}
	ranRound := []lang.Block{{File: "round.toy", From: 2, To: 2}}
	if err := runwire.Kept.SaveHead(root, covermap.Taken{Tree: mapped, Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_other", Ran: ranRound},
		{Package: ".", Test: "test_round", Ran: ranRound},
	}}}); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "a_test.toy"), strings.Replace(other, "= 30 ]", "= 99 ]", 1))
	fixture.WriteFile(t, filepath.Join(root, "b_test.toy"), weak)
	c := headConfig()
	every := func(cov lang.CoverageMap) lastGreenRun { // every unit may run
		return selectionRun{s: mutation.BoundSelection(testruntest.MapOf(cov), toy.Toy{}, c, root, nil, mutation.SelectionFacts{}), vcs: git.Adapter{}, broker: runwire.Broker}
	}

	got := judge.OfLost(lostAtLastGreen(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "a_test.toy", other, every))

	if got.Cause != "test-weakened" || !strings.Contains(got.Reason, "keep.toy:2") {
		t.Errorf("got %+v, want test-weakened naming keep.toy:2", got)
	}
}
