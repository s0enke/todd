package refactor

import (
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
	"github.com/s0enke/todd/internal/runwire"
)

const (
	sinceCalc  = "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	sinceTests = ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\ntest_sub() {\n\t[ \"$(sub 3 2)\" = 1 ]\n}\n"
	sinceAdd   = ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
)

// sinceRoot is a repo whose last green, record and map, holds add, sub
// and their tests.
func sinceRoot(t *testing.T) string {
	t.Helper()
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	files := map[string]string{"calc.toy": sinceCalc, "calc_test.toy": sinceTests}
	root := fixture.Committed(t, files)
	record := base.Record{Files: map[string]string{}, Contents: map[string]string{}}
	for f, s := range files {
		record.Files[f], record.Contents[hash(s)] = hash(s), s
	}
	if err := base.Save(root, record); err != nil {
		t.Fatal(err)
	}
	tests, err := toy.Toy{}.Tests([]byte(sinceTests))
	if err != nil {
		t.Fatal(err)
	}
	if err := runwire.Kept.SaveHead(root, covermap.Taken{
		Tree: covermap.Tree{
			Files: map[string]string{"calc.toy": hash(sinceCalc), "calc_test.toy": hash(sinceTests)},
			Tests: map[string]covermap.TestFile{"calc_test.toy": {Tests: tests}},
		},
		Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
			{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}}},
			{Package: ".", Test: "test_sub", Ran: []lang.Block{{File: "calc.toy", From: 5, To: 5}}},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	return root
}

// A production edit judges the test files changed since the last green
// (#1579): test_sub is gone from calc_test.toy, so sub's line, which only
// it ran there, is lost. The edit moves sub one line down: the lost
// mutant is named where it is with the edit.
func TestChangedTestsSinceJudgesTestFilesForProductionEdit(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := sinceRoot(t)
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), sinceAdd)
	edit := strings.Replace(sinceCalc, "\techo $(($1 + $2))\n", "\tx=$(($2 + $1))\n\techo $x\n", 1)

	got := judge.OfLost(LostBeforeMove(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, headConfig(), root, "calc.toy", edit))

	if got.Cause != "test-weakened" || !strings.Contains(got.Reason, "calc.toy:6") || !strings.Contains(got.Reason, "calc_test.toy") {
		t.Errorf("got %+v, want test-weakened naming calc.toy:6 and calc_test.toy", got)
	}
}

// With no test file changed since the last green, a production edit's
// judging of them runs no tool (#1579).
func TestChangedTestsSinceRunsNothingWithoutChangedTests(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := sinceRoot(t)
	c := headConfig()
	c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

	got := judge.OfLost(LostBeforeMove(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc.toy", strings.Replace(sinceCalc, "$1 + $2", "$2 + $1", 1)))

	b, err := os.ReadFile(c.Metrics)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if got.Verdict != "allow" || strings.Contains(string(b), `"tool run"`) {
		t.Errorf("got %+v and metrics %s, want allow and no tool run", got, b)
	}
}
