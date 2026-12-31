package todd_test

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/check"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// passOneToy is toy with a pass-one helper, toy's own mutation run, and a
// CPU time of a second for each unit of its coverage runs. It keeps the runs
// the helper gets. Embedding the port hides toy's choice of tests, so each
// mutant run is of the whole package.
type passOneToy struct {
	lang.Language
	runs *[]lang.PassOneRun
}

func (p passOneToy) ParseUnits(stdout []byte) (lang.CoverageMap, error) {
	m, err := p.Language.ParseUnits(stdout)
	for i := range m.Units {
		m.Units[i].CPU = time.Second
	}
	return m, err
}

func (p passOneToy) PassOneFor(run lang.PassOneRun) lang.Language {
	*p.runs = append(*p.runs, run)
	return p.Language
}

func (passOneToy) PassOneStats([]byte) lang.PassOneStats { return lang.PassOneStats{} }

func (passOneToy) PassOneFingerprint() string { return "toy" }

func (passOneToy) Preamble([]string) ([]string, string) {
	return []string{"sh", "-c", "echo ran > .todd-toy-preamble"}, ".todd-toy-preamble"
}

func (passOneToy) Times([]byte) (time.Duration, time.Duration, error) {
	return time.Second, 0, nil
}

func (passOneToy) Planned(argv []string, _ lang.MutationRun) []string { return argv }

// A check's whole-package mutant run gets its unmutated results from the
// test run port that the wiring gives it (#1789): the helper's CPU limit is
// Q84's rule on the CPU times of the package's two tests, which only the
// coverage run knows.
func TestMutantRunTakesItsUnmutatedResultsFromTheTestRunPort(t *testing.T) {
	t.Parallel()
	dir := toyFixture(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyCalcTest})
	var runs []lang.PassOneRun
	c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "TODD_MUTATION_TIMEOUT=60s"})

	got := check.Check(runwire.Broker, runwire.Kept, gitAdapter, passOneToy{toy.Toy{}, &runs}, c, dir, "calc.toy", toyCalcGreen)

	if got.Verdict != "allow" {
		t.Fatalf("got %+v, want allow", got)
	}
	if len(runs) != 1 || runs[0].Tests != nil || runs[0].CPULimit != 14*time.Second {
		t.Errorf("helper runs %+v; want one of every test with a CPU limit of 14s", runs)
	}
}
