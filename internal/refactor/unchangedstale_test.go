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

// A map of another version of a file than the last green's, e.g. HEAD's
// when the last green has none (#194), cannot judge a test against the
// last green (#1187, Q101): its lines are others. The edit is a todd-error.
func TestOfGatedWithStaleLastGreenMap(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const round = "round() {\n\techo $((($1 + 5) / 10 * 10))\n}\n"
	const test = ". ./round.toy\ntest_round() {\n\t[ \"$(round 14)\" = 10 ]\n}\ntest_other() {\n\t[ \"$(round 25)\" = 30 ]\n}\n"
	weakened := strings.Replace(test, "[ \"$(round 14)\" = 10 ]", "round 14 >/dev/null", 1)
	broken := strings.Replace(weakened, "= 30 ]", "= 99 ]", 1)
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	files := map[string]string{"round.toy": round, "round_test.toy": test}
	root := fixture.Committed(t, files)
	record := base.Record{Files: map[string]string{}, Contents: map[string]string{}}
	for f, s := range files {
		record.Files[f], record.Contents[hash(s)] = hash(s), s
	}
	if err := base.Save(root, record); err != nil {
		t.Fatal(err)
	}
	if err := Kept.SaveHead(root, covermap.Cache{
		Tree: covermap.Tree{Files: map[string]string{"round.toy": hash("half() {\n\techo $(($1 / 2))\n}\n" + round), "round_test.toy": hash(test)}}, // another round.toy
		Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
			{Package: ".", Test: "test_round", Ran: []lang.Block{{File: "round.toy", From: 5, To: 5}}},
			{Package: ".", Test: "test_other", Ran: []lang.Block{{File: "round.toy", From: 5, To: 5}}},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "round_test.toy"), broken) // a red tree before the edit
	gate := func() judge.Verdict { return judge.Denied("over-implemented", "the gate ran") }

	got := OfGated(result.Kept, mutation.Kept, Kept, git.Adapter{}, toy.Toy{}, headConfig(), root, "round_test.toy", weakened, judge.State{Result: lang.Green, TestsBackToLastGreen: true}, gate)

	if got.Cause != "todd-error" || !strings.Contains(got.Reason, "round.toy") {
		t.Errorf("got %+v, want a todd-error naming round.toy", got)
	}
}
