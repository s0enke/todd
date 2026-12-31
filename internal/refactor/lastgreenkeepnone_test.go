package refactor

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// A mutant no kept unit ran at the last green is not detected there (Q125,
// #1267, roborev 651): no units is no run, where a nil set of units would
// run the whole suite and test_a would kill it.
func TestAtLastGreenOfKeepsNone(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const keep = "keep() {\n\techo kept\n}\n"
	const test = ". ./keep.toy\ntest_a() {\n\t[ \"$(keep)\" = kept ]\n}\n"
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	files := map[string]string{"keep.toy": keep, "keep_test.toy": test}
	root := fixture.Committed(t, files)
	record := base.Record{Files: map[string]string{}, Contents: map[string]string{}}
	for f, s := range files {
		record.Files[f], record.Contents[hash(s)] = hash(s), s
	}
	if err := base.Save(root, record); err != nil {
		t.Fatal(err)
	}
	if err := runwire.Kept.SaveHead(root, covermap.Taken{
		Tree: covermap.Tree{Files: map[string]string{"keep.toy": hash(keep), "keep_test.toy": hash(test)}},
		Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
			{Package: ".", Test: "test_a", Ran: []lang.Block{{File: "keep.toy", From: 2, To: 2}}},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	m := lang.Mutant{File: "keep.toy", Line: 2, Mutator: "statement/remove", ID: "keep.toy:2", Diff: "@@ -2 +2 @@\n-\techo kept\n+:\n"}
	same := func(mu lang.Mutant, _, _ []byte) (lang.Mutant, bool) { return mu, true }

	was, problem := atLastGreenOf(runwire.Kept, git.Adapter{}, toy.Toy{}, headConfig(), root, files, []lang.Mutant{m}, same, func(lang.Unit) bool { return false })

	if problem != "" || was[m] {
		t.Errorf("was %v, problem %q; want not detected: no kept unit ran it", was, problem)
	}
}
