package refactor

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/runwire"
)

// toyAsked is toyScripted that keeps the lines of each question for the
// lines that stand for them. Its answer is empty: a test can run each line.
type toyAsked struct {
	toyScripted
	asked *[][]lang.Line
}

func (k toyAsked) StandingCommand(lines []lang.Line) *lang.Analysis {
	*k.asked = append(*k.asked, lines)
	return &lang.Analysis{Argv: []string{"true"}}
}

func (toyAsked) ParseStanding([]byte) (map[lang.Line]lang.Stand, error) { return nil, nil }

// A test edit in a package without production code judges only the missed
// mutants on lines that the edited tests ran (#493): the one in sub meets
// test_e2e before the edit, the one in add is dropped. If it is not dropped,
// no test ran its line, so the run asks what stands for the lines of both
// mutants. The search for declarations never asks for the line in sub.
func TestOfTestOnlyPackageDropsMissedMutantsItsTestsNeverRan(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "e2e/e2e_test.toy": toyE2E})
	// test_e2e ran add's first and last line, not its body, where toyAdd is.
	const cov = "ran calc.toy 2\nran calc.toy 4\nran calc.toy 5\nran calc.toy 6\nran calc.toy 7\ntook 1000\npass test_e2e e2e\n"
	var asked [][]lang.Line
	k := toyAsked{toyScripted{named: toyGreen, cov: cov, after: toyReport("survived", toyAdd, toySub), log: filepath.Join(t.TempDir(), "runs")}, &asked}
	both := func(lines []lang.Line) bool { // of the mutants
		return slices.Contains(lines, lang.Line{File: "calc.toy", Line: 3}) && slices.Contains(lines, lang.Line{File: "calc.toy", Line: 6})
	}

	v := OfGated(runwire.Broker, runwire.Kept, git.Adapter{}, k, headConfig(), root, "e2e/e2e_test.toy", toyE2EWorded, judge.State{Result: lang.Green}, nil)

	if got := runs(t, k.log); v.Cause != "refactor" || !slices.Contains(got, "units+test_e2e") || slices.ContainsFunc(asked, both) {
		t.Errorf("verdict %+v, runs %v, questions %v; want refactor, a run of test_e2e for sub, no question for lines 3 and 6", v, got, asked)
	}

	// The control: with both mutants, the run on this map asks that question.
	before, err := k.ParseUnits([]byte(cov))
	if err != nil {
		t.Fatal(err)
	}
	asked = nil
	if _, _, problem := mutation.DetectedIn(git.Adapter{}, k, headConfig(), root, map[string]string{}, []lang.Mutant{toyAdd, toySub}, before); problem != "" || !slices.ContainsFunc(asked, both) {
		t.Errorf("problem %q, questions %v; want a question for lines 3 and 6", problem, asked)
	}
}
