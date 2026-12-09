package refactor

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// A changed production file git's diff can't compare is a todd-error, not
// a file whose lines no test ran there (Q101, #1194). It swaps keptLines:
// not parallel.
func TestOfGatedDeniesWhenKeptLinesFail(t *testing.T) {
	keptLines = func(file string, was, now []byte) (map[int]int, string) {
		if file != "round.toy" {
			return cycle.KeptLines(file, was, now)
		}
		return nil, "todd could not compare " + file + " with HEAD (no space left on device)"
	}
	t.Cleanup(func() { keptLines = cycle.KeptLines })
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const round = "round() {\n\techo $((($1 + 5) / 10 * 10))\n}\n"
	const a = ". ./round.toy\ntest_other() {\n\t[ \"$(round 4)\" = 0 ]\n}\n"
	const b = ". ./round.toy\ntest_round() {\n\t[ \"$(round 14)\" = 10 ]\n}\n"
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	files := map[string]string{"round.toy": round, "a_test.toy": a, "b_test.toy": b}
	root := fixture.Committed(t, files)
	record := base.Record{Files: map[string]string{}, Contents: map[string]string{}}
	for f, s := range files {
		record.Files[f], record.Contents[hash(s)] = hash(s), s
	}
	if err := base.Save(root, record); err != nil {
		t.Fatal(err)
	}
	if err := covcache.SaveHead(root, covcache.Cache{
		Tree: covcache.Tree{Files: map[string]string{"round.toy": hash(round), "a_test.toy": hash(a), "b_test.toy": hash(b)}},
		Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
			{Package: ".", Test: "test_round", Ran: []lang.Block{{File: "round.toy", From: 2, To: 2}}},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	// Amber: half() added above round(), a_test.toy broken.
	fixture.WriteFile(t, filepath.Join(root, "round.toy"), "half() {\n\techo $(($1 / 2))\n}\n"+round)
	fixture.WriteFile(t, filepath.Join(root, "a_test.toy"), strings.Replace(a, "= 0 ]", "= 1 ]", 1))
	gate := func() judge.Verdict { return judge.Allowed("refactor", judge.State{Result: lang.Green}) }

	got := OfGated(toy.Toy{}, headConfig(), root, "a_test.toy", a, judge.State{Result: lang.Green, TestsBackToLastGreen: true}, gate)

	if got.Cause != "todd-error" || !strings.Contains(got.Reason, "todd could not compare round.toy") {
		t.Errorf("got %+v, want the diff's problem", got)
	}
}
