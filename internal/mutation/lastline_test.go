package mutation

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

var lastMutant = lang.Mutant{File: "calc.toy", Line: 4, Mutator: "numbers/incrementer", ID: "last"} // on the file's last line

// lastLine is declToy whose listing lists lastMutant, and whose standing
// answer puts its line on a test-file line.
type lastLine struct{ declToy }

func (lastLine) ParseMutation([]byte) ([]lang.Mutant, error) {
	return []lang.Mutant{lastMutant}, nil
}

func (lastLine) StandingCommand([]lang.Line) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"true"}}
}

func (lastLine) ParseStanding([]byte) (map[lang.Line]lang.Stand, error) {
	return map[lang.Line]lang.Stand{{File: "calc.toy", Line: 4}: {Lines: []lang.Line{{File: "calc_test.toy", Line: 3}}}}, nil
}

// A declaration on a file's last line is a declaration too (#911): its
// line is asked about like any other.
func TestDeclarationOnTheLastLine(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + LIMIT))\n}\nLIMIT=10\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 13 ]\n}\n",
	})
	cov := lang.CoverageMap{Units: []lang.Unit{{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc_test.toy", From: 3, To: 3}, {File: "calc.toy", From: 2, To: 2}}}}}
	listed := 0

	got, problem := DeclarationMutants(toddignore.VCS, lastLine{declToy{listed: &listed}}, runner.LoadConfig(), root, cov, []string{"."}, ".", []string{"test_add"})

	if problem != "" || !slices.Equal(got, []lang.Mutant{lastMutant}) {
		t.Errorf("got %v (%q); want %v", got, problem, lastMutant)
	}
}
