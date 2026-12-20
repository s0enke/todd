package refactor

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// badSiblingRun is the first phase's plain run of TestP/bad alone: it and
// its parent fail; TestP/good, not selected, has no result.
func badSiblingRun(lang.Language, runner.Config, string, map[string]string, []lang.Unit) (lang.Result, string, map[lang.UnitID]bool, string) {
	return lang.Red, "", map[lang.UnitID]bool{{".", "TestP"}: false, {".", "TestP/bad"}: false}, ""
}

// In the first phase only the units that failed while mapped run plainly:
// a passing sibling the run did not select does not take its parent's
// failure, so it stays to detect the mutant at the last green (roborev
// 2203, 2221).
func TestPassingAtKeepsAnUnselectedSiblingOfAFailedDataSet(t *testing.T) {
	bad, good := lang.Unit{Package: ".", Test: "TestP/bad", Failed: true}, lang.Unit{Package: ".", Test: "TestP/good"}
	m := lang.Mutant{ID: "m"}
	units := map[lang.Mutant][]lang.Unit{m: {bad, good}}

	moved, _, problem := passingAtEveryBy(badSiblingRun, false, toy.Toy{}, headConfig(), t.TempDir(), []lang.Mutant{m}, []lang.Mutant{m}, units)

	if problem != "" || len(moved) != 1 || len(units[m]) != 1 || units[m][0].Test != good.Test {
		t.Errorf("moved %v, units %v, problem %q; want m with TestP/good alone", moved, units, problem)
	}
}
