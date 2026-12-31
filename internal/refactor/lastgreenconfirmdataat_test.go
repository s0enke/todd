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
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// confirmedWithChangedDataAt is confirmedAtLastGreenOf of the mutant of
// keep.toy's line 2 after data.txt, a file that is no code, changed since
// the last green from 1 to 2, with head data.txt's content at HEAD
// (#1589). test_keep ran that line there and passed; it checks keep's
// output, then check, a test of data.txt.
func confirmedWithChangedDataAt(t *testing.T, head, check string) ([]lang.Mutant, string) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const keep = "keep() {\n\techo kept\n}\n"
	test := ". ./keep.toy\ntest_keep() {\n\t[ \"$(keep)\" = kept ] && " + check + "\n}\n"
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	files := map[string]string{"keep.toy": keep, "keep_test.toy": test}
	root := fixture.Committed(t, map[string]string{"keep.toy": keep, "keep_test.toy": test, "data.txt": head})
	record := base.Record{Files: map[string]string{"data.txt": hash("1\n")}, Contents: map[string]string{}}
	for f, s := range files {
		record.Files[f], record.Contents[hash(s)] = hash(s), s
	}
	if err := base.Save(root, record); err != nil {
		t.Fatal(err)
	}
	if err := runwire.Kept.SaveHead(root, covermap.Taken{
		Tree: covermap.Tree{Files: map[string]string{"keep.toy": hash(keep), "keep_test.toy": hash(test)}},
		Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
			{Package: ".", Test: "test_keep", Ran: []lang.Block{{File: "keep.toy", From: 2, To: 2}}},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "data.txt"), "2\n")
	m := lang.Mutant{File: "keep.toy", Line: 2, Mutator: "statement/remove", ID: "keep.toy:2", Diff: "@@ -2 +2 @@\n-\techo kept\n+:\n"}
	same := func(mu lang.Mutant, _, _ []byte) (lang.Mutant, bool) { return mu, true }
	return confirmedAtLastGreenOf(runwire.Kept, git.Adapter{}, toy.Toy{}, headConfig(), root, files, []lang.Mutant{m}, same, func(lang.Unit) bool { return true })
}

// When HEAD lacks the last green's data.txt, the copy keeps it as on disk,
// and test_keep, which passed at the last green, fails there plainly with
// no mutant: a todd-error that names data.txt (#1589, roborev 1984, 2002).
func TestConfirmedAtLastGreenOfNamesAChangedDataFileNotSetBack(t *testing.T) {
	confirmed, problem := confirmedWithChangedDataAt(t, "0\n", "[ \"$(cat data.txt)\" = 1 ]")

	want := "todd could not confirm the last green's kills: its test test_keep fails in its copy with no mutant. These files changed since the last green and todd could not set them back: data.txt. Repeat the edit; if it fails again, put these files back to their content at the last green, finish the test edit, then change them again (#1589)"
	if problem != want || len(confirmed) != 0 {
		t.Errorf("confirmed %v, problem %q; want none and %q", confirmed, problem, want)
	}
}
