package added

import (
	"errors"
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

// standingFails is toy whose coverage never sees calc.toy's line 3 and
// whose answer of which lines stand for it doesn't parse.
type standingFails struct{ toy.Toy }

func (k standingFails) ParseUnits(stdout []byte) (lang.CoverageMap, error) {
	cov, err := k.Toy.ParseUnits(stdout)
	for i, u := range cov.Units {
		cov.Units[i].Ran = slices.DeleteFunc(slices.Clone(u.Ran), func(b lang.Block) bool { return b.File == "calc.toy" && b.From == 3 })
	}
	return cov, err
}

func (standingFails) StandingCommand([]lang.Line) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"true"}}
}

func (standingFails) ParseStanding([]byte) (map[lang.Line]lang.Stand, error) {
	return nil, errors.New("no answer")
}

// Of can't tell which added test meets a mutant on a line no test ran
// when it can't tell the lines standing for it (#920): it says so.
func TestOfSaysWhenStandingFails(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	old := ". ./calc.toy\ntest_double() {\n\tdouble 2 >/dev/null\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "double() {\n\tr=$(($1 * 2))\n\techo $r\n}\n",
		"calc_test.toy": old,
	})
	c := runner.LoadConfig()
	c.TestTimeout = time.Minute

	kills, problem := Of(base.MapsFor, base.Kept, git.Adapter{}, standingFails{}, c, root, "calc_test.toy", old+"test_twice() {\n\t[ \"$(double 3)\" = 6 ]\n}\n")

	if problem == "" {
		t.Errorf("kills %v, no problem; want todd to say it can't tell the lines standing for line 3", kills)
	}
}
