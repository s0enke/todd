package mutation

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// standingUnits is passTwoUnits with a fixed standing answer.
type standingUnits struct {
	passTwoUnits
	answer map[lang.Line]lang.Stand
}

func (standingUnits) StandingCommand([]lang.Line) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"true"}}
}

func (k standingUnits) ParseStanding([]byte) (map[lang.Line]lang.Stand, error) { return k.answer, nil }

// With a store, a mutant in a file that a copy may run unseen also meets
// the units of the lines standing for its own (#920): the map without the
// units of the detection map still names the unseen files (#1596).
func TestPassTwoWithAStoreKeepsTheUnseenFiles(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // the user's cache on macOS
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\tadd 2 3\n}\ntest_copy() {\n\tadd 1 1\n}\n",
	})
	m := lang.Mutant{ID: "m1", File: "calc.toy", Line: 2, Mutator: "statement/remove", Diff: "@@ -2 +2 @@\n-\techo $(($1 + $2))\n+:\n"}
	k := standingUnits{
		passTwoUnits: passTwoUnits{log: filepath.Join(t.TempDir(), "runs.log")},
		answer:       map[lang.Line]lang.Stand{{File: "calc.toy", Line: 2}: {Lines: []lang.Line{{File: "calc.toy", Line: 9}}}},
	}
	cov := lang.CoverageMap{ // test_copy ran only line 9: the line standing for line 2
		Units: []lang.Unit{
			{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}}},
			{Package: ".", Test: "test_copy", Ran: []lang.Block{{File: "calc.toy", From: 9, To: 9}}},
		},
		Unseen:   []string{"calc.toy"},
		Packages: map[string]string{".": "."},
	}
	var heard domaineventtest.Memory
	c := runner.ConfigFrom(nil)
	c.Cache, c.Events = t.TempDir(), &heard
	c.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}

	if _, _, problem := DetectedIn(git.Adapter{}, k, c, root, map[string]string{}, []lang.Mutant{m}, cov); problem != "" {
		t.Fatal(problem)
	}

	var met []int
	for _, e := range heard.Events() {
		if e, ok := e.(domainevent.MutantNeededPassTwo); ok {
			met = append(met, e.Units)
		}
	}
	if !slices.Equal(met, []int{2}) {
		t.Errorf("units that met the mutant: %v; want [2], test_add and test_copy", met)
	}
}
