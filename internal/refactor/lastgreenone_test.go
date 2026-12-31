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

// lastGreenOfOne asks atLastGreenOf about the mutant of keep.toy's line 2
// ("echo kept"), at a last green whose map has test_a, a test of body
// test, marked failed and ran line 2. It says whether the mutant was
// detected there.
func lastGreenOfOne(t *testing.T, test string) (bool, string) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	files := map[string]string{"keep.toy": "keep() {\n\techo kept\n}\n", "keep_test.toy": ". ./keep.toy\ntest_a() {\n" + test + "}\n"}
	root := fixture.Committed(t, files)
	record := base.Record{Files: map[string]string{}, Contents: map[string]string{}}
	tree := covermap.Tree{Files: map[string]string{}}
	for f, s := range files {
		record.Files[f], record.Contents[hash(s)], tree.Files[f] = hash(s), s, hash(s)
	}
	if err := base.Save(root, record); err != nil {
		t.Fatal(err)
	}
	if err := runwire.Kept.SaveHead(root, covermap.Taken{Tree: tree, Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_a", Failed: true, Ran: []lang.Block{{File: "keep.toy", From: 2, To: 2}}},
	}}}); err != nil {
		t.Fatal(err)
	}
	m := lang.Mutant{File: "keep.toy", Line: 2, Mutator: "statement/remove", ID: "keep.toy:2", Diff: "@@ -2 +2 @@\n-\techo kept\n+:\n"}
	same := func(mu lang.Mutant, _, _ []byte) (lang.Mutant, bool) { return mu, true }
	was, problem := atLastGreenOf(runwire.Kept, git.Adapter{}, toy.Toy{}, headConfig(), root, files, []lang.Mutant{m}, same, func(lang.Unit) bool { return true })
	return was[m], problem
}
