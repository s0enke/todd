package mutation

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// namedUnits is toy whose runs run no test: a units run fails each unit
// named test_fails, passes the others and runs no test when given none; a
// run of all tests fails.
type namedUnits struct{ toy.Toy }

const unitRecords = `for t; do a=pass; [ "$t" = test_fails ] && a=fail; echo "$a $t"; done`

func (namedUnits) UnitsCommand(_ func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	argv := []string{"sh", "-c", unitRecords, "sh"}
	for _, u := range units {
		argv = append(argv, u.Test)
	}
	return argv
}

func (namedUnits) TestCommand(time.Duration) []string {
	return []string{"sh", "-c", unitRecords, "sh", "test_fails"}
}

// A mutant whose stored killer passes on it now survives when no other
// unit is left to run (#637), and is detected when another unit fails on
// it: of those that cover it, also in a file a copy may run unseen (#920).
func TestRunMutantAfterPassingKiller(t *testing.T) {
	files := map[string]string{"calc.toy": "sub() {\n\techo $(($1 - $2))\n}\n"}
	root := fixture.Committed(t, files)
	m := lang.Mutant{File: "calc.toy", Line: 2, Mutator: "statement/remove", Diff: "@@ -2 +2 @@\n-\techo $(($1 - $2))\n+:\n"}
	ran := []lang.Block{{File: "calc.toy", From: 2, To: 2}}
	killer := lang.Unit{Package: ".", Test: "test_sub", Ran: ran}
	other := lang.Unit{Package: ".", Test: "test_fails", Ran: ran}
	for _, c := range []struct {
		name     string
		cov      lang.CoverageMap
		survived bool
	}{
		{name: "the killer covers it alone", cov: lang.CoverageMap{Units: []lang.Unit{killer}}, survived: true},
		{name: "another covering unit fails", cov: lang.CoverageMap{Units: []lang.Unit{killer, other}}},
		{name: "unseen file: only the covering units run", cov: lang.CoverageMap{Units: []lang.Unit{killer}, Unseen: []string{"calc.toy"}}, survived: true},
	} {
		p := covcache.PlanAgainst(covcache.Covering(c.cov.Units, m), lang.UnitID{killer.Package, killer.Test})

		survived, _, problem := runMutant(toddignore.VCS, namedUnits{}, runner.ConfigFrom(nil), root, files, m, p, covcache.PlanAgainst(covcache.Covering(c.cov.Units, m), lang.UnitID{}))

		if survived != c.survived || problem != "" {
			t.Errorf("%s: survived %v, problem %q; want %v", c.name, survived, problem, c.survived)
		}
	}
}
