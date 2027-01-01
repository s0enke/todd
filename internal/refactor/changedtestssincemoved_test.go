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

// A test deleted since the last green loses nothing if a test that is left
// has its check (#1579, #2128): test_ops detects the mutant of sub that the
// deleted test_sub detected.
func TestChangedTestsSinceAllowsADeletedTestWhoseCheckAnotherHas(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	ops := ". ./calc.toy\ntest_ops() {\n\t[ \"$(add 2 3) $(sub 3 2)\" = \"5 1\" ]\n}\n"
	all := ops + "test_sub() {\n\t[ \"$(sub 3 2)\" = 1 ]\n}\n"
	files := map[string]string{"calc.toy": sinceCalc, "calc_test.toy": all}
	root := fixture.Committed(t, files)
	record := base.Record{Files: map[string]string{}, Contents: map[string]string{}}
	for f, s := range files {
		record.Files[f], record.Contents[hash(s)] = hash(s), s
	}
	if err := base.Save(root, record); err != nil {
		t.Fatal(err)
	}
	tests, err := toy.Toy{}.Tests([]byte(all))
	if err != nil {
		t.Fatal(err)
	}
	if err := runwire.Kept.SaveHead(root, covermap.Taken{
		Tree: covermap.Tree{Files: record.Files, Tests: map[string]covermap.TestFile{"calc_test.toy": {Tests: tests}}},
		Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
			{Package: ".", Test: "test_ops", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}, {File: "calc.toy", From: 5, To: 5}}},
			{Package: ".", Test: "test_sub", Ran: []lang.Block{{File: "calc.toy", From: 5, To: 5}}},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), ops)
	c := headConfig()
	c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

	got := judge.OfLost(LostBeforeMove(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc.toy", strings.Replace(sinceCalc, "$1 + $2", "$2 + $1", 1)))

	b, err := os.ReadFile(c.Metrics)
	if err != nil {
		t.Fatal(err)
	}
	if got.Verdict != "allow" || !strings.Contains(string(b), `"pass 1 run"`) {
		t.Errorf("got %+v and metrics %s, want allow after a pass 1 run", got, b)
	}
}
