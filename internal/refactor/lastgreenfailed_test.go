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

// A unit that failed at the last green confirms no kill there (#1505): it
// fails on every mutant. test_bad failed there and ran lines 2 and 3;
// test_good ran line 2 and detects its mutant. The mutant of line 2 is
// held, the one of line 3, which only test_bad ran, is not.
func TestAtLastGreenOfSkipsFailed(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const keep = "keep() {\n\techo kept\n\techo more\n}\n"
	const test = ". ./keep.toy\ntest_good() {\n\t[ \"$(keep)\" = \"$(printf 'kept\\nmore')\" ]\n}\ntest_bad() {\n\tkeep >/dev/null\n\tfalse\n}\n"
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
			{Package: ".", Test: "test_good", Ran: []lang.Block{{File: "keep.toy", From: 2, To: 2}}},
			{Package: ".", Test: "test_bad", Failed: true, Ran: []lang.Block{{File: "keep.toy", From: 2, To: 3}}},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	first := lang.Mutant{File: "keep.toy", Line: 2, Mutator: "statement/remove", ID: "keep.toy:2", Diff: "@@ -2 +2 @@\n-\techo kept\n+:\n"}
	second := lang.Mutant{File: "keep.toy", Line: 3, Mutator: "statement/remove", ID: "keep.toy:3", Diff: "@@ -3 +3 @@\n-\techo more\n+:\n"}
	same := func(mu lang.Mutant, _, _ []byte) (lang.Mutant, bool) { return mu, true }

	was, problem := atLastGreenOf(runwire.Kept, git.Adapter{}, toy.Toy{}, headConfig(), root, files, []lang.Mutant{first, second}, same, func(lang.Unit) bool { return true })

	if problem != "" || !was[first] || was[second] {
		t.Errorf("was %v, problem %q; want only the mutant of line 2 detected", was, problem)
	}
}
