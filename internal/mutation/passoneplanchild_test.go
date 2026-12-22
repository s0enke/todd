package mutation

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// Pass one's plan names, beside a mutant's tests, those of them that reach
// its statement's line through a child process (#1740).
func TestPassOnePlanByChild(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
	cov := lang.CoverageMap{Units: []lang.Unit{
		{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}}},
		{Package: ".", Test: "test_binary", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2, Child: true}}},
	}, Packages: map[string]string{".": "."}}
	m := lang.Mutant{ID: "m1", File: "calc.toy", Line: 2, Mutator: "statement/remove"}

	run, _, problem := passOnePlan(git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root, map[string]string{}, ".", []lang.Mutant{m}, cov)

	if problem != "" || len(run) != 1 || !slices.Equal(run[0].Tests, []string{"test_add", "test_binary"}) || !slices.Equal(run[0].ByChild, []string{"test_binary"}) {
		t.Errorf("run %+v, problem %q; want m1 against test_add and test_binary, the second by a child", run, problem)
	}
}
