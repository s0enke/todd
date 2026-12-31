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

// Beside a mutant no kept unit ran at the last green, one a kept unit ran
// is still asked there (Q125, #1267, roborev 651): only test_a ran line 2,
// only test_b line 3, and keep keeps test_b.
func TestAtLastGreenOfKeepsSome(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const keep = "keep() {\n\techo kept\n\techo more\n}\n"
	const test = ". ./keep.toy\ntest_a() {\n\t[ \"$(keep)\" = \"$(printf 'kept\\nmore')\" ]\n}\ntest_b() {\n\t[ \"$(keep)\" = \"$(printf 'kept\\nmore')\" ]\n}\n"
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
			{Package: ".", Test: "test_b", Ran: []lang.Block{{File: "keep.toy", From: 3, To: 3}}},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	unkept := lang.Mutant{File: "keep.toy", Line: 2, Mutator: "statement/remove", ID: "keep.toy:2", Diff: "@@ -2 +2 @@\n-\techo kept\n+:\n"}
	kept := lang.Mutant{File: "keep.toy", Line: 3, Mutator: "statement/remove", ID: "keep.toy:3", Diff: "@@ -3 +3 @@\n-\techo more\n+:\n"}
	same := func(mu lang.Mutant, _, _ []byte) (lang.Mutant, bool) { return mu, true }

	was, problem := atLastGreenOf(runwire.Kept, git.Adapter{}, toy.Toy{}, headConfig(), root, files, []lang.Mutant{unkept, kept}, same, func(u lang.Unit) bool { return u.Test == "test_b" })

	if problem != "" || was[unkept] || !was[kept] {
		t.Errorf("was %v, problem %q; want only line 3's mutant detected", was, problem)
	}
}
