package mutation

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// namedUnits is Go whose runs need no toolchain: a units run fails each
// unit named TestFails, passes the others and runs no test when given
// none; a run of all tests fails.
type namedUnits struct{ golang.Go }

const unitEvents = `for t; do a=pass; [ "$t" = TestFails ] && a=fail; printf '{"Action":"run","Package":"example.com/calc","Test":"%s"}\n{"Action":"%s","Package":"example.com/calc","Test":"%s"}\n' "$t" "$a" "$t"; done`

func (namedUnits) UnitsCommand(_ func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	argv := []string{"sh", "-c", unitEvents, "sh"}
	for _, u := range units {
		argv = append(argv, u.Test)
	}
	return argv
}

func (namedUnits) TestCommand(time.Duration) []string {
	return []string{"sh", "-c", unitEvents, "sh", "TestFails"}
}

// A mutant whose stored killer passes on it now survives when no other
// unit is left to run (#637), and is detected when another unit fails on
// it: of those that cover it, or of all tests for an embedded file.
func TestRunMutantAfterPassingKiller(t *testing.T) {
	files := map[string]string{"calc.go": "package calc\n\nfunc Sub(a, b int) int {\n\treturn a - b\n}\n"}
	root := fixture.Committed(t, files)
	m := lang.Mutant{File: "calc.go", Line: 4, Mutator: "arithmetic/base", Diff: "@@ -4 +4 @@\n-\treturn a - b\n+\treturn a + b\n"}
	ran := []lang.Block{{File: "calc.go", From: 4, To: 4}}
	killer := lang.Unit{Package: "example.com/calc", Test: "TestSub", Ran: ran}
	other := lang.Unit{Package: "example.com/calc", Test: "TestFails", Ran: ran}
	for _, c := range []struct {
		name     string
		cov      lang.CoverageMap
		survived bool
	}{
		{name: "the killer covers it alone", cov: lang.CoverageMap{Units: []lang.Unit{killer}}, survived: true},
		{name: "another covering unit fails", cov: lang.CoverageMap{Units: []lang.Unit{killer, other}}},
		{name: "embedded: all tests run", cov: lang.CoverageMap{Units: []lang.Unit{killer}, Embedded: []string{"calc.go"}}},
	} {
		p := covcache.PlanFor(c.cov, m, [2]string{killer.Package, killer.Test})

		survived, _, problem := runMutant(namedUnits{}, runner.ConfigFrom(nil), root, files, m, p, covcache.PlanFor(c.cov, m, [2]string{}))

		if survived != c.survived || problem != "" {
			t.Errorf("%s: survived %v, problem %q; want %v", c.name, survived, problem, c.survived)
		}
	}
}
