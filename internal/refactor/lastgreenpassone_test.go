package refactor

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"sync"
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
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// lastGreenPassOne is a toy that is also a PassOner (#1148): it counts the
// pass-one runs asked of it, and each runs a helper that writes no report,
// so every mutant is left to its own run.
type lastGreenPassOne struct {
	toy.Toy
	mu   *sync.Mutex
	runs *int
}

func (p lastGreenPassOne) PassOneFor(lang.PassOneRun) lang.Language {
	p.mu.Lock()
	defer p.mu.Unlock()
	*p.runs++
	return lastGreenPassOneRun{p.Toy}
}

func (lastGreenPassOne) PassOneStats([]byte) lang.PassOneStats { return lang.PassOneStats{} }

func (lastGreenPassOne) PassOneFingerprint() string { return "fp" }

// lastGreenPassOneRun is lastGreenPassOne's helper run: it writes no report.
type lastGreenPassOneRun struct{ toy.Toy }

func (lastGreenPassOneRun) Mutation(string, []string) ([]string, string) {
	return []string{"true"}, "report"
}

// A mutant moved back to the last green takes pass one there by the last
// green map's packages (#1148), as Caught's other callers do.
func TestLastGreenTakesPassOne(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const round = "round() {\n\techo $((($1 + 5) / 10 * 10))\n}\n"
	const keep = "keep() {\n\techo kept\n}\n"
	const test = ". ./round.toy\n. ./keep.toy\ntest_round() {\n\t[ \"$(round 14)\" = 10 ] && [ \"$(keep)\" = kept ]\n}\n"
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
	if err := runwire.Kept.SaveHead(root, covermap.Taken{
		Tree: covermap.Tree{Files: map[string]string{"round.toy": hash(round), "keep.toy": hash(keep), "round_test.toy": hash(test)}},
		Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
			{Package: ".", Test: "test_round", CPU: time.Second, Ran: []lang.Block{{File: "round.toy", From: 2, To: 2}, {File: "keep.toy", From: 2, To: 2}}},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "round.toy"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	l := lastGreenPassOne{mu: &sync.Mutex{}, runs: new(int)}
	c := headConfig()
	c.PassOne = true
	every := func(cov lang.CoverageMap) lastGreenRun { // every unit may run
		return selectionRun{s: mutation.BoundSelection(testruntest.MapOf(cov), l, c, root, nil, mutation.SelectionFacts{}), vcs: git.Adapter{}, broker: runwire.Broker}
	}

	judge.OfLost(lostAtLastGreen(runwire.Broker, runwire.Kept, git.Adapter{}, l, c, root, "round_test.toy", ". ./round.toy\n. ./keep.toy\n", every))

	if *l.runs == 0 {
		t.Error("no pass-one run at the last green; want the moved-back mutants through pass one")
	}
}
