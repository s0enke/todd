package added

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// copyRun is toy whose calc.toy also runs as a copy coverage can't see
// (Q105): its map leaves out line 3, which only the copy runs, and lists
// calc.toy as unseen; line 3 stands for line 2.
type copyRun struct{ toy.Toy }

func (k copyRun) ParseUnits(stdout []byte) (lang.CoverageMap, error) {
	cov, err := k.Toy.ParseUnits(stdout)
	for i, u := range cov.Units {
		cov.Units[i].Ran = slices.DeleteFunc(slices.Clone(u.Ran), func(b lang.Block) bool { return b.File == "calc.toy" && b.From == 3 })
	}
	cov.Unseen = []string{"calc.toy"}
	return cov, err
}

func (copyRun) StandingCommand([]lang.Line) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"true"}}
}

func (copyRun) ParseStanding([]byte) (map[lang.Line]lang.Stand, error) {
	return map[lang.Line]lang.Stand{{File: "calc.toy", Line: 3}: {Lines: []lang.Line{{File: "calc.toy", Line: 2}}}}, nil
}

// A mutant on a line only a copy runs counts for the added test that runs
// it, which coverage sees run the line standing for it (#920, Q105).
func TestOfCountsAMutantOnlyACopyRuns(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	old := ". ./calc.toy\ntest_double() {\n\tdouble 2 >/dev/null\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "double() {\n\tr=$(($1 * 2))\n\techo $r\n}\n",
		"calc_test.toy": old,
	})
	c := runner.LoadConfig()
	c.TestTimeout = time.Minute

	kills, problem := Of(base.MapsFor, base.Kept, git.Adapter{}, copyRun{}, c, root, "calc_test.toy", old+"test_twice() {\n\t[ \"$(double 3)\" = 6 ]\n}\n")

	if problem != "" || !slices.ContainsFunc(kills, func(m lang.Mutant) bool { return m.Line == 3 }) {
		t.Errorf("kills %v, problem %q; want test_twice's kill of a line-3 mutant", kills, problem)
	}
}
