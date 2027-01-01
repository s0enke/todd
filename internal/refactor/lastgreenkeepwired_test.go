package refactor

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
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

// idleOnly is toy whose mutation runs only test_idle, the one test that
// passes after the edit below.
type idleOnly struct{ toy.Toy }

func (k idleOnly) Mutation(dir string, funcs []string) ([]string, string) {
	return k.TestsMutation(dir, funcs, []string{"test_idle"}, 0)
}

// At the last green only the edited tests say whether a mutant is lost
// (Q125, #1267, roborev 655): test_check, unedited, detected keep.toy:2
// there and fails since gone() was removed, so pass two misses the mutant
// too, but test_idle, the edited test, never checked it.
func TestLastGreenAsksOnlyEditedTests(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const keep = "keep() {\n\techo kept\n}\ngone() {\n\techo gone\n}\n"
	const a = ". ./keep.toy\ntest_idle() {\n\tkeep >/dev/null\n}\n"
	const b = ". ./keep.toy\ntest_check() {\n\t[ \"$(keep)\" = kept ] && [ \"$(gone)\" = gone ]\n}\n"
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	files := map[string]string{"keep.toy": keep, "a_test.toy": a, "b_test.toy": b}
	root := fixture.Committed(t, files)
	record := base.Record{Files: map[string]string{}, Contents: map[string]string{}}
	for f, s := range files {
		record.Files[f], record.Contents[hash(s)] = hash(s), s
	}
	if err := base.Save(root, record); err != nil {
		t.Fatal(err)
	}
	if err := runwire.Kept.SaveHead(root, covermap.Taken{
		Tree: covermap.Tree{Files: map[string]string{"keep.toy": hash(keep), "a_test.toy": hash(a), "b_test.toy": hash(b)}},
		Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
			{Package: ".", Test: "test_idle", Ran: []lang.Block{{File: "keep.toy", From: 2, To: 2}}},
			{Package: ".", Test: "test_check", Ran: []lang.Block{{File: "keep.toy", From: 2, To: 2}, {File: "keep.toy", From: 5, To: 5}}},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "keep.toy"), "keep() {\n\techo kept\n}\n")
	c := headConfig()
	idle := func(cov lang.CoverageMap) lastGreenRun { // test_idle, the one test that passes after the edit
		return selectionRun{s: mutation.BoundSelection(testruntest.MapOf(cov), toy.Toy{}, c, root, nil, mutation.SelectionFacts{Passing: []lang.UnitID{{".", "test_idle"}}}), vcs: git.Adapter{}, broker: runwire.Broker}
	}

	got := judge.OfLost(lostAtLastGreen(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "a_test.toy", ". ./keep.toy\ntest_idle() {\n\t:\n}\n", idle))

	if got.Verdict != "allow" {
		t.Errorf("got %+v, want an allow: the edited test_idle detected nothing at the last green", got)
	}
}
