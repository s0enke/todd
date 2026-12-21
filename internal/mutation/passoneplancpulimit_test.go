package mutation

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// Pass one plans each mutant at the CPU limit of the units its wall limit
// comes from (#1439): their CPU times in the map. A covering unit without a
// CPU time plans it without one, so the helper keeps the wall limit.
func TestPassOnePlanCPULimit(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"})
	add := lang.Unit{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}}, Elapsed: time.Second, CPU: 3 * time.Second}
	cov := lang.CoverageMap{Units: []lang.Unit{
		add,
		{Package: ".", Test: "test_sub", Ran: []lang.Block{{File: "calc.toy", From: 5, To: 5}}, Elapsed: time.Second},
	}, Packages: map[string]string{".": "."}}
	addM := lang.Mutant{ID: "m1", File: "calc.toy", Line: 2, Mutator: "statement/remove"}
	subM := lang.Mutant{ID: "m2", File: "calc.toy", Line: 5, Mutator: "statement/remove"}

	run, _, problem := passOnePlan(toddignore.VCS, toy.Toy{}, runner.LoadConfig(), root, map[string]string{}, ".", []lang.Mutant{addM, subM}, cov)

	want := runner.CPULimit([]lang.Unit{add})
	if problem != "" || len(run) != 2 || want == 0 || run[0].CPULimit != want || run[1].CPULimit != 0 {
		t.Errorf("run %+v, problem %q; want test_add's CPU limit %s on m1, none on m2", run, problem, want)
	}
}
