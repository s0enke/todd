package refactor

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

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

// funcsMutated is toy, noting the functions each mutation run mutates.
type funcsMutated struct {
	toy.Toy
	funcs *[]string
}

func (f funcsMutated) Mutation(dir string, funcs []string) ([]string, string) {
	*f.funcs = append(*f.funcs, funcs...)
	return f.Toy.Mutation(dir, funcs)
}

func (f funcsMutated) TestsMutation(dir string, funcs, tests []string, limit time.Duration) ([]string, string) {
	*f.funcs = append(*f.funcs, funcs...)
	return f.Toy.TestsMutation(dir, funcs, tests, limit)
}

func (f funcsMutated) MutantList(dir string, funcs []string) ([]string, string) {
	*f.funcs = append(*f.funcs, funcs...)
	return f.Toy.MutantList(dir, funcs)
}

// A changed production file whose unchanged lines no test changed since the
// last green ran there adds no mutants before the gate (#1194).
func TestOfGatedMutatesNoChangedFileItsChangedTestsNeverRan(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const round = "round() {\n\techo $((($1 + 5) / 10 * 10))\n}\n"
	const keep = "keep() {\n\techo kept\n}\n"
	const a = ". ./round.toy\ntest_round() {\n\t[ \"$(round 14)\" = 10 ]\n}\n"
	const b = ". ./keep.toy\ntest_keep() {\n\t[ \"$(keep)\" = kept ]\n}\n"
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	files := map[string]string{"round.toy": round, "keep.toy": keep, "a_test.toy": a, "b_test.toy": b}
	root := fixture.Committed(t, files)
	record := base.Record{Files: map[string]string{}, Contents: map[string]string{}}
	for f, s := range files {
		record.Files[f], record.Contents[hash(s)] = hash(s), s
	}
	if err := base.Save(root, record); err != nil {
		t.Fatal(err)
	}
	tests, err := toy.Toy{}.Tests([]byte(b))
	if err != nil {
		t.Fatal(err)
	}
	if err := Kept.SaveHead(root, covermap.Cache{
		Tree: covermap.Tree{
			Files: map[string]string{"round.toy": hash(round), "keep.toy": hash(keep), "a_test.toy": hash(a), "b_test.toy": hash(b)},
			Tests: map[string]covermap.TestFile{"b_test.toy": {Tests: tests}},
		},
		Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
			{Package: ".", Test: "test_round", Ran: []lang.Block{{File: "round.toy", From: 2, To: 2}}},
			{Package: ".", Test: "test_keep", Ran: []lang.Block{{File: "keep.toy", From: 2, To: 2}}},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	// Amber: half() added above round(), a_test.toy broken, and test_keep
	// reworded.
	fixture.WriteFile(t, filepath.Join(root, "round.toy"), "half() {\n\techo $(($1 / 2))\n}\n"+round)
	fixture.WriteFile(t, filepath.Join(root, "a_test.toy"), strings.Replace(a, "= 10 ]", "= 11 ]", 1))
	fixture.WriteFile(t, filepath.Join(root, "b_test.toy"), strings.Replace(b, "= kept ]", "= \"kept\" ]", 1))
	gate := func() judge.Verdict { return judge.Allowed("refactor", judge.State{Result: lang.Green}) }
	var funcs []string

	got := OfGated(result.Kept, mutation.Kept, Kept, git.Adapter{}, funcsMutated{funcs: &funcs}, headConfig(), root, "a_test.toy", a, judge.State{Result: lang.Green, TestsBackToLastGreen: true}, gate)

	if got.Cause != "refactor" || !slices.Contains(funcs, "keep") || slices.Contains(funcs, "round") || slices.Contains(funcs, "half") {
		t.Errorf("got %+v, mutated %v; want the gate's allow, keep mutated and no function of round.toy", got, funcs)
	}
}
