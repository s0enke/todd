package refactor

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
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

// lastGreenKiller is a toy that is also a PassOner whose helper run reports
// keep.toy:2 killed, whatever its tests do (Q89).
type lastGreenKiller struct{ toy.Toy }

func (k lastGreenKiller) PassOneFor(lang.PassOneRun) lang.Language {
	return lastGreenKillerRun(k)
}

func (lastGreenKiller) PassOneStats([]byte) lang.PassOneStats { return lang.PassOneStats{} }

func (lastGreenKiller) PassOneFingerprint() string { return "fp" }

// lastGreenKillerRun is lastGreenKiller's helper run.
type lastGreenKillerRun struct{ toy.Toy }

func (lastGreenKillerRun) Mutation(string, []string) ([]string, string) {
	return []string{"bash", "-c", `printf 'killed keep.toy 2 \techo kept\n' > report`}, "report"
}

// A kill pass one reports at the last green counts only once a run alone
// repeats it (Q89, #549): here the tests at the last green run keep's line
// but check nothing of it, so the run alone misses the mutant and the edit
// is a refactor.
func TestLastGreenConfirmsPassOneKillsAlone(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const round = "round() {\n\techo $((($1 + 5) / 10 * 10))\n}\n"
	const keep = "keep() {\n\techo kept\n}\n"
	const test = ". ./round.toy\n. ./keep.toy\ntest_round() {\n\t[ \"$(round 14)\" = 10 ] && keep >/dev/null\n}\n"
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
	c := headConfig()
	c.PassOne = true
	every := func(cov lang.CoverageMap) lastGreenRun { // every unit may run
		return selectionRun{s: mutation.BoundSelection(testruntest.MapOf(cov), lastGreenKiller{}, c, root, nil, mutation.SelectionFacts{}), vcs: git.Adapter{}, broker: runwire.Broker}
	}

	got := judge.OfLost(lostAtLastGreen(runwire.Broker, runwire.Kept, git.Adapter{}, lastGreenKiller{}, c, root, "round_test.toy", ". ./round.toy\n. ./keep.toy\n", every))

	if got.Verdict != "allow" || got.Cause != "refactor" {
		t.Errorf("got %+v, want a refactor allow: no run alone repeats pass one's kill", got)
	}
}
