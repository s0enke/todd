package refactor

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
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

// toyNoKeeper is toy without lang.Keeper: it can't tell where the lines a
// removal kept went.
type toyNoKeeper struct{ lang.Language }

// The test edit that ends a removal on a tree that doesn't build is judged
// against the last green (#1026): the last green's map, moved through the
// removal, names the remaining lines the deleted test ran. None: a
// refactor. A mutant on one that the tests after the edit miss is moved
// back to the last green and run there (#1028): lost if the tests that
// ran it there detect it. Without that map, or with one todd can't move,
// a todd-error.
func TestLastGreen(t *testing.T) {
	const round = "round() {\n\techo $((($1 + 5) / 10 * 10))\n}\n"
	const twice = "round() {\n\techo r\n}\nkept() {\n\techo k\n}\n"
	const keep = "keep() {\n\techo kept\n}\n"
	const old = ". ./round.toy\n. ./keep.toy\ntest_round() {\n\t[ \"$(round 14)\" = 10 ] && [ \"$(keep)\" = kept ]\n}\n"
	const other = "test_other() {\n\t:\n}\n"
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	ranRound := []lang.Block{{File: "round.toy", From: 2, To: 2}}
	ranBoth := []lang.Block{{File: "round.toy", From: 2, To: 2}, {File: "keep.toy", From: 2, To: 2}}
	for _, tc := range []struct {
		name   string
		l      lang.Language
		was    string       // round.toy at the last green
		ran    []lang.Block // what test_round ran at the last green; nil: no map
		mapOf  string       // the round.toy the map is of
		now    string       // round.toy after the removal
		cause  string
		reason string // in the reason, if not ""
		test   string // round_test.toy at the last green, if not old
	}{
		{"the deleted test ran only deleted lines", toy.Toy{}, round, ranRound, round, "", "refactor", "", ""},
		{"a deleted function moves a remaining one up", toy.Toy{}, twice, ranRound, twice, "kept() {\n\techo k\n}\n", "refactor", "", ""},
		{"a remaining line it ran moved up, undetected there", toy.Toy{}, twice, []lang.Block{{File: "round.toy", From: 5, To: 5}}, twice, "kept() {\n\techo k\n}\n", "refactor", "",
			". ./round.toy\n. ./keep.toy\ntest_round() {\n\t[ \"$(round 14)\" = r ]\n}\n"},
		{"it ran a remaining line no test detects now", toy.Toy{}, round, ranBoth, round, "", "test-weakened", "keep.toy:2", ""},
		{"the deleted test would detect it", toy.Toy{}, round, []lang.Block{{File: "keep.toy", From: 2, To: 2}}, round, "", "test-weakened", "keep.toy:2",
			". ./round.toy\n. ./keep.toy\ntest_round() {\n\t[ \"$(keep)\" = kept ]\n}\n"},
		{"only a test that didn't run it there detects it", toy.Toy{}, round, []lang.Block{{File: "keep.toy", From: 2, To: 2}}, round, "", "refactor", "",
			". ./round.toy\n. ./keep.toy\ntest_round() {\n\t:\n}\ntest_keep() {\n\t[ \"$(keep)\" = kept ]\n}\n"},
		{"a kept line changed its indent", toy.Toy{}, round, ranRound, round, "round() {\n  echo $((($1 + 5) / 10 * 10))\n}\n", "todd-error", "back to the last green", ""},
		{"no map of the last green", toy.Toy{}, round, nil, round, "", "todd-error", "", ""},
		{"a map of another version", toy.Toy{}, round, ranRound, "round() {\n}\n", "", "todd-error", "", ""},
		{"more than a deletion", toy.Toy{}, round, ranRound, round, "round() {\n\techo 0\n}\n", "todd-error", "", ""},
		{"an adapter without Keeper", toyNoKeeper{toy.Toy{}}, round, ranRound, round, "", "todd-error", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			test := cmp.Or(tc.test, old)
			files := map[string]string{"round.toy": tc.was, "keep.toy": keep, "round_test.toy": test, "other_test.toy": other}
			root := fixture.Committed(t, files)
			record := base.Record{Files: map[string]string{}, Contents: map[string]string{}}
			for f, s := range files {
				record.Files[f], record.Contents[hash(s)] = hash(s), s
			}
			if err := base.Save(root, record); err != nil {
				t.Fatal(err)
			}
			if tc.ran != nil {
				if err := runwire.Kept.SaveHead(root, covermap.Taken{
					Tree: covermap.Tree{Files: map[string]string{"round.toy": hash(tc.mapOf), "keep.toy": hash(keep), "round_test.toy": hash(test), "other_test.toy": hash(other)}},
					Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
						{Package: ".", Test: "test_round", Ran: tc.ran},
						{Package: ".", Test: "test_other"},
					}},
				}); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.WriteFile(filepath.Join(root, "round.toy"), []byte(tc.now), 0o644); err != nil {
				t.Fatal(err)
			}
			c := headConfig()
			every := func(cov lang.CoverageMap) lastGreenRun { // every unit may run
				return selectionRun{s: mutation.BoundSelection(testruntest.MapOf(cov), tc.l, c, root, nil, mutation.SelectionFacts{}), vcs: git.Adapter{}, broker: runwire.Broker}
			}

			got := judge.OfLost(lostAtLastGreen(runwire.Broker, runwire.Kept, git.Adapter{}, tc.l, c, root, "round_test.toy", ". ./round.toy\n. ./keep.toy\n", every))

			if got.Cause != tc.cause || !strings.Contains(got.Reason, tc.reason) {
				t.Errorf("got %+v, want %s naming %q", got, tc.cause, tc.reason)
			}
		})
	}
}
