package mutation

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// standsFor is toy with a fixed standing answer (#852); each time it is
// asked, its command logs "asked".
type standsFor struct {
	toy.Toy
	log    string
	answer map[lang.Line]lang.Stand
}

func (k standsFor) StandingCommand([]lang.Line) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"sh", "-c", `echo asked >> "$1"`, "sh", k.log}}
}

func (k standsFor) ParseStanding([]byte) (map[lang.Line]lang.Stand, error) { return k.answer, nil }

// A mutant no unit ran meets the covering tests of the lines standing for
// it, and one whose line nothing uses is dropped, not a survivor; the
// answer is asked once for both (#852).
func TestDetectedInPlansThroughStandingLines(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	used := lang.Mutant{ID: "m1", File: "calc.toy", Line: 2, Mutator: "statement/remove", Diff: "@@ -2 +2 @@\n-\techo $(($1 + $2))\n+:\n"}
	unused := lang.Mutant{ID: "m2", File: "calc.toy", Line: 5, Mutator: "statement/remove", Diff: "@@ -5 +5 @@\n-\techo $(($1 - $2))\n+:\n"}
	k := standsFor{log: filepath.Join(t.TempDir(), "asked.log"), answer: map[lang.Line]lang.Stand{
		{File: "calc.toy", Line: 2}: {Lines: []lang.Line{{File: "calc.toy", Line: 9}}},
		{File: "calc.toy", Line: 5}: {},
	}}
	cov := lang.CoverageMap{ // test_add ran line 9 only: the line standing for line 2
		Units:    []lang.Unit{{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 9, To: 9}}}},
		Packages: map[string]string{".": "."},
	}

	left, by, problem := DetectedIn(base.Kept, git.Adapter{}, k, runner.LoadConfig(), root, map[string]string{}, []lang.Mutant{used, unused}, cov)

	if problem != "" || len(left) != 0 || by[used] != (lang.UnitID{".", "test_add"}) {
		t.Errorf("survivors %v, detected by %v, problem %q; want %s detected by test_add, %s dropped", left, by, problem, used.ID, unused.ID)
	}
	if b, _ := os.ReadFile(k.log); strings.Count(string(b), "asked") != 1 {
		t.Errorf("asked %q, want once", b)
	}
}
