package weakened

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
)

// passOneToy is toyCanned that is also a PassOner (#1148): PassOneFor records
// each run's tests, and the helper run writes an empty report, so every
// mutant falls back to its own run and the verdicts stay toyCanned's.
type passOneToy struct {
	toyCanned
	tests *[][]string
}

func (p passOneToy) PassOneFor(run lang.PassOneRun) lang.Language {
	for _, m := range run.Mutants {
		*p.tests = append(*p.tests, m.Tests)
	}
	return passOneToyRun{p}
}

// ParseUnits gives each unit a CPU time, so a pass-one run has a CPU limit
// (#1791).
func (p passOneToy) ParseUnits(stdout []byte) (lang.CoverageMap, error) {
	cov, err := p.toyCanned.ParseUnits(stdout)
	for i := range cov.Units {
		cov.Units[i].CPU = time.Second
	}
	return cov, err
}

func (passOneToy) PassOneStats([]byte) lang.PassOneStats { return lang.PassOneStats{} }

func (passOneToy) PassOneFingerprint() string { return "fp" }

// passOneToyRun is passOneToy's helper run.
type passOneToyRun struct{ passOneToy }

func (passOneToyRun) Mutation(string, []string) ([]string, string) {
	return []string{"sh", "-c", ": > report"}, "report"
}

// With pass one on, the touched tests that still pass meet each candidate
// first through pass one too (#1148), by the packages of the map after the
// edit: add goes through it once as a candidate and once against test_add.
func TestOfFirstRunTakesPassOne(t *testing.T) {
	root, log := toyProject(t)
	both := toyCoverage(toyUnit("test_add", false, toyLines(1, 3)), toyUnit("test_sub", false, toyLines(4, 6), toyLines(1, 3)))
	k := passOneToy{toyCanned{before: both, after: both, list: toyListed(toyAdd), catch: map[string]string{"test_add": toyAddLine}, catchAfter: map[string]string{"test_add": toyAddLine}, log: log}, &[][]string{}}
	c := config()
	c.PassOne = true

	_, lost, problem := Of(k, c, root, "calc_test.toy", toyWeakAdd, judge.State{Result: lang.Red, Units: map[lang.UnitID]bool{{toyPkg, "test_add"}: true}})

	want := [][]string{{"test_add"}, {"test_add"}}
	if len(lost) != 0 || problem != "" || !slices.EqualFunc(*k.tests, want, slices.Equal) {
		t.Errorf("lost %v, problem %q, pass-one tests %v; want none lost, %v", ids(lost), problem, *k.tests, want)
	}
}

// With pass one on, the other covering tests meet a candidate the touched
// tests miss through pass one too (#1148): add goes through it as a candidate,
// against the weakened test_add, then against test_sub, the one test that ran
// its line after the edit.
func TestOfCoveringRunTakesPassOne(t *testing.T) {
	root, log := toyProject(t)
	both := toyCoverage(toyUnit("test_add", false, toyLines(1, 3)), toyUnit("test_sub", false, toyLines(4, 6), toyLines(1, 3)))
	subOnly := toyCoverage(toyUnit("test_add", false), toyUnit("test_sub", false, toyLines(4, 6), toyLines(1, 3)))
	k := passOneToy{toyCanned{before: both, after: subOnly, list: toyListed(toyAdd), catch: map[string]string{"test_add": toyAddLine}, catchAfter: map[string]string{"test_sub": toyAddLine}, log: log}, &[][]string{}}
	c := config()
	c.PassOne = true

	_, lost, problem := Of(k, c, root, "calc_test.toy", toyWeakAdd, judge.State{Result: lang.Red, Units: map[lang.UnitID]bool{{toyPkg, "test_add"}: true}})

	want := [][]string{{"test_add"}, {"test_add"}, {"test_sub"}}
	if len(lost) != 0 || problem != "" || !slices.EqualFunc(*k.tests, want, slices.Equal) {
		t.Errorf("lost %v, problem %q, pass-one tests %v; want none lost, %v", ids(lost), problem, *k.tests, want)
	}
}
