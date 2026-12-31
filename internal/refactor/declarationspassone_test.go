package refactor

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// declaredPassOne is declared that is also a PassOner (#1350): its helper
// run writes report, and its stats name removed as taken out by the type
// check.
type declaredPassOne struct {
	declared
	report  string
	removed []lang.PassOneRemoved
}

func (p declaredPassOne) PassOneFor(lang.PassOneRun) lang.Language {
	return declaredPassOneRun{report: p.report}
}

// ParseUnits gives each unit a CPU time, so the pass-one run has a CPU limit
// (#1791).
func (p declaredPassOne) ParseUnits(stdout []byte) (lang.CoverageMap, error) {
	cov, err := p.declared.ParseUnits(stdout)
	for i := range cov.Units {
		cov.Units[i].CPU = time.Second
	}
	return cov, err
}

func (p declaredPassOne) PassOneStats([]byte) lang.PassOneStats {
	return lang.PassOneStats{TypeCheckRemovedMutants: p.removed}
}

func (declaredPassOne) PassOneFingerprint() string { return "fp" }

// declaredPassOneRun is declaredPassOne's helper run: it writes its report.
type declaredPassOneRun struct {
	toy.Toy
	report string
}

func (r declaredPassOneRun) Mutation(string, []string) ([]string, string) {
	return []string{"sh", "-c", "printf '" + r.report + "' > report"}, "report"
}

// A declaration mutant goes through pass one first (#1350): one it kills,
// or one its type check removes, is caught with no run of its covering
// units, though the loosened test would miss it in that run.
func TestDeclarationsTakePassOne(t *testing.T) {
	for _, row := range []struct {
		name, report string
		removed      []lang.PassOneRemoved
	}{
		{name: "killed", report: `killed calc.toy 1 LIMIT=10\n`},
		{name: "removed", removed: []lang.PassOneRemoved{{File: "calc.toy", Line: 1, Mutator: "statement/remove", ID: "calc.toy:1"}}},
	} {
		t.Run(row.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			test := func(check string) string {
				return ". ./calc.toy\ntest_add() {\n\t" + check + "\n}\n\ntest_limit() {\n\t[ \"$LIMIT\" = 10 ]\n}\n"
			}
			root := fixture.Committed(t, map[string]string{
				"calc.toy":      "LIMIT=10\n\nadd() {\n\techo $(($1 + $2 + LIMIT - 10))\n}\n\nsub() {\n\techo $(($1 - $2))\n}\n",
				"calc_test.toy": test(`[ "$(add 2 3)" = 5 ]`),
			})
			c := runner.LoadConfig()
			c.TestTimeout = 10 * time.Second
			c.Base = "HEAD"
			c.PassOne = true
			answered := 0
			var named []string
			l := declaredPassOne{declared: declared{answered: &answered, named: &named}, report: row.report, removed: row.removed}

			got := OfGated(runwire.Broker, runwire.Kept, git.Adapter{}, l, c, root, "calc_test.toy", test(`[ -n "$(add 2 3)" ]`), judge.State{Result: lang.Green}, nil)

			if got.Verdict != "allow" || got.Cause != "refactor" {
				t.Errorf("got %s %q (%s), want allow \"refactor\": pass one caught the declaration's mutant", got.Verdict, got.Cause, got.Reason)
			}
		})
	}
}
