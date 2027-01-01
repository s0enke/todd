package refactor

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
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

// The kills at the last green are confirmed alone after pass two, and only
// up to the first that stands (#1504): test_keep checked both lines of
// keep() there and checks nothing after the edit, so both mutants are
// lost, and one run alone confirms the first.
func TestLastGreenConfirmsLeftUpToFirst(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const keep = "keep() {\n\techo kept\n\techo more\n}\n"
	const test = ". ./keep.toy\ntest_keep() {\n\t[ \"$(keep)\" = \"$(printf 'kept\\nmore')\" ]\n}\n"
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
			{Package: ".", Test: "test_keep", Ran: []lang.Block{{File: "keep.toy", From: 2, To: 3}}},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	c := headConfig()
	c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")
	every := func(cov lang.CoverageMap) lastGreenRun { // every unit may run
		return selectionRun{s: mutation.BoundSelection(testruntest.MapOf(cov), toy.Toy{}, c, root, nil, mutation.SelectionFacts{}), vcs: git.Adapter{}, broker: runwire.Broker}
	}

	got := judge.OfLost(lostAtLastGreen(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "keep_test.toy", ". ./keep.toy\ntest_keep() {\n\tkeep >/dev/null\n}\n", every))

	b, _ := os.ReadFile(c.Metrics)
	var confirms []map[string]any
	for d := json.NewDecoder(bytes.NewReader(b)); d.More(); {
		var rec map[string]any
		if err := d.Decode(&rec); err != nil {
			t.Fatal(err)
		}
		if rec["msg"] == "lost confirm" {
			confirms = append(confirms, rec)
		}
	}
	if got.Cause != "test-weakened" || !strings.Contains(got.Reason, "(confirmed alone)") {
		t.Errorf("got %+v, want test-weakened naming the mutant confirmed alone", got)
	}
	if len(confirms) != 1 || confirms[0]["candidates"] != 2.0 || confirms[0]["tried"] != 1.0 {
		t.Errorf("got %v, want one \"lost confirm\" line with candidates 2, tried 1", confirms)
	}
}
