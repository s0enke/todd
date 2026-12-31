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

// At the last green only the units keep keeps run a mutant (Q125, #1267):
// test_a and test_b both ran keep's line there, only test_a checks it, so
// with test_b alone the mutant is not detected.
func TestAtLastGreenOfKeeps(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const keep = "keep() {\n\techo kept\n}\n"
	const test = ". ./keep.toy\ntest_a() {\n\t[ \"$(keep)\" = kept ]\n}\ntest_b() {\n\tkeep >/dev/null\n}\n"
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
	ran := []lang.Block{{File: "keep.toy", From: 2, To: 2}}
	if err := runwire.Kept.SaveHead(root, covermap.Taken{
		Tree: covermap.Tree{Files: map[string]string{"keep.toy": hash(keep), "keep_test.toy": hash(test)}},
		Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
			{Package: ".", Test: "test_a", Ran: ran},
			{Package: ".", Test: "test_b", Ran: ran},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	m := lang.Mutant{File: "keep.toy", Line: 2, Mutator: "statement/remove", ID: "keep.toy:2", Diff: "@@ -2 +2 @@\n-\techo kept\n+:\n"}
	same := func(mu lang.Mutant, _, _ []byte) (lang.Mutant, bool) { return mu, true }

	for _, c := range []struct {
		name string
		keep func(lang.Unit) bool
		want bool
	}{
		{"all", func(lang.Unit) bool { return true }, true},
		{"test_b", func(u lang.Unit) bool { return u.Test == "test_b" }, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			was, problem := atLastGreenOf(runwire.Kept, git.Adapter{}, toy.Toy{}, headConfig(), root, files, []lang.Mutant{m}, same, c.keep)
			if problem != "" || was[m] != c.want {
				t.Errorf("was %v, problem %q; want detected %v", was, problem, c.want)
			}
		})
	}
}
