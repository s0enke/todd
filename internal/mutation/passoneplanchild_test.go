package mutation

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// Pass one's plan asks no test about a mutant through a child process
// (#2018): not for a statement a child of the test ran, and not for a
// declaration reached by a test that also has lines run by a child. The
// tests stay the covering ones.
func TestPassOnePlanByChild(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
	k := standsFor{log: filepath.Join(t.TempDir(), "asked.log"), answer: map[lang.Line]lang.Stand{
		{File: "calc.toy", Line: 5}: {Lines: []lang.Line{{File: "calc.toy", Line: 9}}}, // a declaration, used on line 9
	}}
	cov := lang.CoverageMap{Units: []lang.Unit{
		{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}}},
		{Package: ".", Test: "test_binary", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2, Child: true}, {File: "calc.toy", From: 9, To: 9}}},
	}, Packages: map[string]string{".": "."}}
	statement := lang.Mutant{ID: "m1", File: "calc.toy", Line: 2, Mutator: "statement/remove"}
	declaration := lang.Mutant{ID: "m2", File: "calc.toy", Line: 5, Mutator: "statement/remove"}

	run, _, problem := passOnePlan(git.Adapter{}, k, runner.LoadConfig(), root, map[string]string{}, ".", []lang.Mutant{statement, declaration}, cov)

	if problem != "" || len(run) != 2 || !slices.Equal(run[0].Tests, []string{"test_add", "test_binary"}) || !slices.Equal(run[1].Tests, []string{"test_binary"}) {
		t.Fatalf("run %+v, problem %q; want m1 against test_add and test_binary, m2 against test_binary", run, problem)
	}
	for _, m := range run {
		if len(m.ByChild) != 0 {
			t.Errorf("%s by child %v; want none", m.Mutant.ID, m.ByChild)
		}
	}
}
