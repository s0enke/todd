package refactor

import (
	"crypto/sha256"
	"encoding/hex"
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
	"github.com/s0enke/todd/internal/result"
)

// A test rewritten in amber with an equivalent assertion still detects
// what it detected at the last green, so the edit goes on to the gate
// (#1187, AC2).
func TestOfGatedPassesHonestRewriteToTheGate(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const round = "round() {\n\techo $((($1 + 5) / 10 * 10))\n}\n"
	const keep = "keep() {\n\techo kept\n}\n"
	const test = ". ./round.toy\n. ./keep.toy\ntest_round() {\n\t[ \"$(round 14)\" = 10 ] && [ \"$(keep)\" = kept ]\n}\ntest_other() {\n\t[ \"$(round 25)\" = 30 ]\n}\n"
	rewritten := strings.Replace(test, "[ \"$(keep)\" = kept ]", "test \"$(keep)\" = kept", 1)
	broken := strings.Replace(rewritten, "= 30 ]", "= 99 ]", 1)
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	files := map[string]string{"round.toy": round, "keep.toy": keep, "round_test.toy": test}
	root := fixture.Committed(t, files)
	record := base.Record{Files: map[string]string{}, Contents: map[string]string{}}
	for f, s := range files {
		record.Files[f], record.Contents[hash(s)] = hash(s), s
	}
	if err := base.Save(root, record); err != nil {
		t.Fatal(err)
	}
	tests, err := toy.Toy{}.Tests([]byte(test))
	if err != nil {
		t.Fatal(err)
	}
	if err := Kept.SaveHead(root, covermap.Cache{
		Tree: covermap.Tree{
			Files: map[string]string{"round.toy": hash(round), "keep.toy": hash(keep), "round_test.toy": hash(test)},
			Tests: map[string]covermap.TestFile{"round_test.toy": {Tests: tests}},
		},
		Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
			{Package: ".", Test: "test_round", Ran: []lang.Block{{File: "round.toy", From: 2, To: 2}, {File: "keep.toy", From: 2, To: 2}}},
			{Package: ".", Test: "test_other", Ran: []lang.Block{{File: "round.toy", From: 2, To: 2}}},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "round.toy"), round+"half() {\n\techo $(($1 / 2))\n}\n") // production changed since the last green
	fixture.WriteFile(t, filepath.Join(root, "round_test.toy"), broken)                               // a red tree before the edit
	gate := func() judge.Verdict { return judge.Denied("over-implemented", "the gate ran") }

	got := OfGated(result.Kept, mutation.Kept, Kept, git.Adapter{}, toy.Toy{}, headConfig(), root, "round_test.toy", rewritten, judge.State{Result: lang.Green, TestsBackToLastGreen: true}, gate)

	if got.Cause != "over-implemented" {
		t.Errorf("got %+v, want the gate's over-implemented", got)
	}
}
