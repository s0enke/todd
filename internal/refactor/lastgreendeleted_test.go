package refactor

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/runport/cached"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/mutation"
)

// emptyEditErrs is toy whose test file edit fails on an empty new file, as
// Go's does on a missing source.
type emptyEditErrs struct{ toy.Toy }

func (k emptyEditErrs) TestFileEdit(old, new []byte) (lang.TestFileEdit, error) {
	if len(new) == 0 {
		return lang.TestFileEdit{}, errors.New("no package clause")
	}
	return k.Toy.TestFileEdit(old, new)
}

// A test file of the last green deleted in amber steps is judged when
// another file's edit brings the tests back (#1192): its tests, exactly,
// are the deleted ones, also where the language can't read an edit to an
// empty file. A mutant only they detected is lost.
func TestLastGreenJudgesDeletedTestFile(t *testing.T) {
	const round = "round() {\n\techo $((($1 + 5) / 10 * 10))\n}\n"
	const keep = "keep() {\n\techo kept\n}\n"
	const a = ". ./round.toy\ntest_other() {\n\t[ \"$(round 25)\" = 30 ]\n}\n"
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	for _, tc := range []struct {
		name    string
		l       lang.Language
		passing []lang.UnitID // the units that pass after the edit; nil: every unit
		b       string        // the deleted b_test.toy at the last green
		ran     lang.Block    // what its test ran there
		cause   string
		reason  string // in the reason, if not ""
	}{
		{"its test alone detected a mutant", toy.Toy{}, nil, ". ./keep.toy\ntest_keep() {\n\t[ \"$(keep)\" = kept ]\n}\n",
			lang.Block{File: "keep.toy", From: 2, To: 2}, "test-weakened", "keep.toy:2"},
		{"its tests, not the package's", emptyEditErrs{}, []lang.UnitID{}, "test_idle() {\n\t:\n}\n", lang.Block{}, "refactor", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			files := map[string]string{"round.toy": round, "keep.toy": keep, "a_test.toy": a, "b_test.toy": tc.b}
			root := fixture.Committed(t, files)
			record := base.Record{Files: map[string]string{}, Contents: map[string]string{}}
			for f, s := range files {
				record.Files[f], record.Contents[hash(s)] = hash(s), s
			}
			if err := base.Save(root, record); err != nil {
				t.Fatal(err)
			}
			var ran []lang.Block
			if tc.ran.File != "" {
				ran = []lang.Block{tc.ran}
			}
			tests, err := toy.Toy{}.Tests([]byte(tc.b))
			if err != nil {
				t.Fatal(err)
			}
			var name string
			for n := range tests {
				name = n
			}
			if err := cached.SaveHead(root, covermap.Cache{
				Tree: covermap.Tree{Files: map[string]string{"round.toy": hash(round), "keep.toy": hash(keep), "a_test.toy": hash(a), "b_test.toy": hash(tc.b)}},
				Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
					{Package: ".", Test: "test_other", Ran: []lang.Block{{File: "round.toy", From: 2, To: 2}}},
					{Package: ".", Test: name, Ran: ran},
				}},
			}); err != nil {
				t.Fatal(err)
			}
			// Amber: a_test.toy broken, b_test.toy deleted.
			fixture.WriteFile(t, filepath.Join(root, "a_test.toy"), strings.Replace(a, "= 30 ]", "= 99 ]", 1))
			if err := os.Remove(filepath.Join(root, "b_test.toy")); err != nil {
				t.Fatal(err)
			}
			c := headConfig()
			selected := func(cov lang.CoverageMap) lastGreenRun {
				return selectionRun{mutation.NewSelection(tc.l, c, root, mutation.SelectionFacts{Map: cov, Passing: tc.passing})}
			}

			got := lastGreenRunBy(git.Adapter{}, tc.l, c, root, "a_test.toy", a, selected)

			if got.Cause != tc.cause || !strings.Contains(got.Reason, tc.reason) {
				t.Errorf("got %+v, want %s naming %q", got, tc.cause, tc.reason)
			}
		})
	}
}
