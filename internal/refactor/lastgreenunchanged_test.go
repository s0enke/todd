package refactor

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// commentsUnkept is toy whose Kept, like Go's, keeps no comment line.
type commentsUnkept struct{ toy.Toy }

func (commentsUnkept) Kept(old, _ []byte) (map[int]int, bool) {
	kept := map[int]int{}
	for i, line := range strings.Split(string(old), "\n") {
		if !strings.HasPrefix(strings.TrimSpace(line), "#") {
			kept[i+1] = i + 1
		}
	}
	return kept, true
}

// A mutant of a file unchanged since the last green runs there as it is
// (#1199), though its diff drops a comment line Kept doesn't keep.
func TestAtLastGreenUnchangedFile(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // macOS: ~/Library/Caches
	const keep = "keep() {\n\t# c\n\techo kept\n}\n"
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
			{Package: ".", Test: "test_a", Ran: []lang.Block{{File: "keep.toy", From: 3, To: 3}}},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	m := lang.Mutant{File: "keep.toy", Line: 3, Mutator: "statement/remove", ID: "keep.toy:3", Diff: "@@ -2,2 +2 @@\n-\t# c\n-\techo kept\n+:\n"}

	was, problem := atLastGreen(runwire.Kept, git.Adapter{}, commentsUnkept{}, headConfig(), root, files, []lang.Mutant{m}, func(lang.Unit) bool { return true })

	if problem != "" || !was[m] {
		t.Errorf("was %v, problem %q; want detected at the last green", was, problem)
	}
}
