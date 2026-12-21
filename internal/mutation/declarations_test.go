package mutation

import (
	"errors"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

var (
	limitMutant = lang.Mutant{File: "calc.toy", Line: 1, Mutator: "numbers/incrementer", ID: "limit"} // a top-level line
	addMutant   = lang.Mutant{File: "calc.toy", Line: 4, Mutator: "statement/remove", ID: "add"}      // a body line
)

// declToy is toy whose listing lists limitMutant and addMutant, or fails
// (no report), and counts its listings.
type declToy struct {
	toy.Toy
	listed *int
	fails  bool
}

func (d declToy) MutantList(string, []string) ([]string, string) {
	*d.listed++
	if d.fails {
		return []string{"true"}, "report"
	}
	return []string{"sh", "-c", "echo > report"}, "report"
}

func (declToy) ParseMutation([]byte) ([]lang.Mutant, error) {
	return []lang.Mutant{limitMutant, addMutant}, nil
}

// declStanding is declToy that answers the top-level line with a test-file
// line standing for it, or fails.
type declStanding struct {
	declToy
	fails bool
}

func (declStanding) StandingCommand([]lang.Line) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"true"}}
}

func (s declStanding) ParseStanding([]byte) (map[lang.Line]lang.Stand, error) {
	if s.fails {
		return nil, errors.New("not the answer")
	}
	return map[lang.Line]lang.Stand{{File: "calc.toy", Line: 1}: {Lines: []lang.Line{{File: "calc_test.toy", Line: 3}}}}, nil
}

// The declaration mutants of a test edit (#855): of a dir's whole listing,
// those on a line its edited tests did not run themselves but reach
// through the lines standing for it, a data set of theirs included. One
// only other tests reach is not theirs; an adapter with no standing answer
// lists nothing. Only a dir holding a line they reach is listed, as the
// answer comes first (#911): lib holds functions only. A listing or answer
// that fails is a problem.
func TestDeclarationMutants(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "LIMIT=10\n\nadd() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = $((LIMIT - 5)) ]\n}\n\ntest_other() {\n\t[ \"$(add 1 1)\" = 2 ]\n}\n",
		"lib/lib.toy":   "sub() {\n\techo $(($1 - $2))\n}\n",
	})
	cov := lang.CoverageMap{Units: []lang.Unit{
		{Package: ".", Test: "test_add/one", Ran: []lang.Block{{File: "calc_test.toy", From: 3, To: 3}, {File: "calc.toy", From: 4, To: 4}}},
		{Package: ".", Test: "test_other", Ran: []lang.Block{{File: "calc_test.toy", From: 7, To: 7}}},
		{Package: "elsewhere", Test: "test_other", Ran: []lang.Block{{File: "calc_test.toy", From: 3, To: 3}}}, // another package's test of that name
	}}
	c := runner.LoadConfig()
	for _, row := range []struct {
		name                  string
		answer                bool
		listFails, standFails bool
		dirs                  []string
		tests                 []string
		want                  []lang.Mutant
		lists                 int
		problem               bool
	}{
		{name: "reached by an edited test", answer: true, tests: []string{"test_add"}, want: []lang.Mutant{limitMutant}, lists: 1},
		{name: "reached only by another test", answer: true, tests: []string{"test_other"}},
		{name: "no standing answer", tests: []string{"test_add"}},
		{name: "the listing fails", answer: true, listFails: true, tests: []string{"test_add"}, lists: 1, problem: true},
		{name: "the answer fails", answer: true, standFails: true, tests: []string{"test_add"}, problem: true},
		{name: "two dirs, one reached", answer: true, dirs: []string{".", "lib"}, tests: []string{"test_add"}, want: []lang.Mutant{limitMutant}, lists: 1},
	} {
		t.Run(row.name, func(t *testing.T) {
			listed := 0
			var l lang.Language = declToy{listed: &listed}
			if row.answer {
				l = declStanding{declToy{listed: &listed, fails: row.listFails}, row.standFails}
			}
			dirs := row.dirs
			if dirs == nil {
				dirs = []string{"."}
			}

			got, problem := DeclarationMutants(toddignore.VCS, l, c, root, cov, dirs, ".", row.tests)

			if (problem != "") != row.problem || !slices.Equal(got, row.want) || listed != row.lists {
				t.Errorf("got %v (%q), listed %d times; want %v, listed %d, a problem: %v", got, problem, listed, row.want, row.lists, row.problem)
			}
		})
	}
}
