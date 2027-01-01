package refactor

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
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

// lostSinceOf logs how many of the mutants the edited tests miss were held
// at the last green, the ones pass two runs on (#1277): test_idle checked
// keep() there and only ran gone(), so of the two it misses after the edit
// one was held.
func TestLostSinceLogsHeld(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const keep = "keep() {\n\techo kept\n}\ngone() {\n\techo gone\n}\n"
	const a = ". ./keep.toy\ntest_idle() {\n\t[ \"$(keep)\" = kept ] && gone >/dev/null\n}\n"
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	files := map[string]string{"keep.toy": keep, "a_test.toy": a}
	root := fixture.Committed(t, files)
	record := base.Record{Files: map[string]string{}, Contents: map[string]string{}}
	for f, s := range files {
		record.Files[f], record.Contents[hash(s)] = hash(s), s
	}
	if err := base.Save(root, record); err != nil {
		t.Fatal(err)
	}
	if err := runwire.Kept.SaveHead(root, covermap.Taken{
		Tree: covermap.Tree{Files: map[string]string{"keep.toy": hash(keep), "a_test.toy": hash(a)}},
		Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
			{Package: ".", Test: "test_idle", Ran: []lang.Block{{File: "keep.toy", From: 2, To: 2}, {File: "keep.toy", From: 5, To: 5}}},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	c := headConfig()
	c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")
	every := func(cov lang.CoverageMap) lastGreenRun { // every unit may run
		return selectionRun{s: mutation.BoundSelection(testruntest.MapOf(cov), toy.Toy{}, c, root, nil, mutation.SelectionFacts{}), vcs: git.Adapter{}, broker: runwire.Broker}
	}

	judge.OfLost(lostAtLastGreen(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "a_test.toy", ". ./keep.toy\ntest_idle() {\n\tkeep >/dev/null && gone >/dev/null\n}\n", every))

	b, _ := os.ReadFile(c.Metrics)
	var got []map[string]any
	for d := json.NewDecoder(bytes.NewReader(b)); d.More(); {
		var rec map[string]any
		if err := d.Decode(&rec); err != nil {
			t.Fatal(err)
		}
		if rec["msg"] == "lost since held" {
			got = append(got, rec)
		}
	}
	if len(got) != 1 || got[0]["missed"] != 2.0 || got[0]["held"] != 1.0 {
		t.Errorf("got %v, want one \"lost since held\" line with missed 2, held 1", got)
	}
}
