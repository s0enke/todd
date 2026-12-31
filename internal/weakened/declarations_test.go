package weakened

import (
	"errors"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// declaring is toy whose listing lists the mutant of its top-level LIMIT
// line, and whose standing answer puts that line on add's body, which
// uses it. With wholeFails, a listing of a whole dir fails (no report);
// with failsAfter, every answer after the first fails.
type declaring struct {
	toy.Toy
	wholeFails, failsAfter bool
	answered               *int
}

func (d declaring) MutantList(_ string, funcs []string) ([]string, string) {
	if d.wholeFails && funcs == nil {
		return []string{"true"}, "report"
	}
	return []string{"sh", "-c", `printf 'killed calc.toy 1 LIMIT=10\n' > report`}, "report"
}

func (declaring) StandingCommand([]lang.Line) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"true"}}
}

func (d declaring) ParseStanding([]byte) (map[lang.Line]lang.Stand, error) {
	*d.answered++
	if d.failsAfter && *d.answered > 1 {
		return nil, errors.New("not the answer")
	}
	return map[lang.Line]lang.Stand{{File: "calc.toy", Line: 1}: {Lines: []lang.Line{{File: "calc.toy", Line: 4}}}}, nil
}

// A test edit that ends red inspects the declarations its touched tests
// reach too (#855): loosening test_add's check, which caught LIMIT's
// mutant, loses it, while another changed test fails. A listing of the
// declarations, or a standing answer after the edit, that fails is todd's
// problem.
func TestOfLosesADeclaration(t *testing.T) {
	for _, row := range []struct {
		name                   string
		wholeFails, failsAfter bool
		lost                   int
		problem                bool
	}{
		{name: "loosened", lost: 1},
		{name: "the listing fails", wholeFails: true, problem: true},
		{name: "the answer after fails", failsAfter: true, problem: true},
	} {
		t.Run(row.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			tests := func(add, sub string) string {
				return ". ./calc.toy\ntest_add() {\n\t" + add + "\n}\n\ntest_sub() {\n\t" + sub + "\n}\n"
			}
			root := fixture.Committed(t, map[string]string{
				"calc.toy":      "LIMIT=10\n\nadd() {\n\techo $(($1 + $2 + LIMIT - 10))\n}\n\nsub() {\n\techo $(($1 - $2))\n}\n",
				"calc_test.toy": tests(`[ "$(add 2 3)" = 5 ]`, `[ "$(sub 3 2)" = 1 ]`),
			})
			answered := 0
			l := declaring{wholeFails: row.wholeFails, failsAfter: row.failsAfter, answered: &answered}

			touched, _, lost, problem := OfLost(runwire.Broker, runwire.Kept, git.Adapter{}, l, config(), root, "calc_test.toy", tests(`[ -n "$(add 2 3)" ]`, `[ "$(sub 3 2)" = 2 ]`), judge.State{Result: lang.Red, Units: map[lang.UnitID]bool{{toyPkg, "test_add"}: true}})

			if (problem != "") != row.problem || len(touched) != 1 || touched[0] != "test_add" || len(lost) != row.lost || row.lost > 0 && lost[0].Line != 1 {
				t.Errorf("got %v %v %q; want test_add touched, %d lost on calc.toy:1, a problem: %v", touched, lost, problem, row.lost, row.problem)
			}
		})
	}
}
