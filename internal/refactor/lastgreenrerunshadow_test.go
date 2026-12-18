package refactor

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// The plain rerun of a unit that failed while mapped leaves the last
// green's tree as it was (roborev 1435): test_a caches its first run in a
// file and passes on every later run that finds it, so a rerun in the
// tree itself would hide the mutant from the mutant runs that copy it.
func TestAtLastGreenOfRerunLeavesTree(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const keep = "keep() {\n\techo kept\n}\n"
	const test = ". ./keep.toy\ntest_a() {\n\t[ -f cached ] && return 0\n\t: > cached\n\t[ \"$(keep)\" = kept ]\n}\n"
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
	if err := covcache.SaveHead(root, covcache.Cache{
		Tree: covcache.Tree{Files: map[string]string{"keep.toy": hash(keep), "keep_test.toy": hash(test)}},
		Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
			{Package: ".", Test: "test_a", Failed: true, Ran: []lang.Block{{File: "keep.toy", From: 2, To: 2}}},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	m := lang.Mutant{File: "keep.toy", Line: 2, Mutator: "statement/remove", ID: "keep.toy:2", Diff: "@@ -2 +2 @@\n-\techo kept\n+:\n"}
	same := func(mu lang.Mutant, _, _ []byte) (lang.Mutant, bool) { return mu, true }

	was, problem := atLastGreenOf(toy.Toy{}, headConfig(), root, files, []lang.Mutant{m}, same, func(lang.Unit) bool { return true })

	if problem != "" || !was[m] {
		t.Errorf("was %v, problem %q; want the mutant detected", was, problem)
	}
}
