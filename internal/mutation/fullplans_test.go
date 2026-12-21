package mutation

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// A mutant's full plan is the units that would meet it: those that ran
// its line, else those of the lines standing for it (#920), with no
// killer run first; one whose line nothing uses meets none.
func TestFullPlans(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"})
	ran := lang.Mutant{ID: "m1", File: "calc.toy", Line: 2}
	stands := lang.Mutant{ID: "m2", File: "calc.toy", Line: 5}
	add, use := lang.Unit{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}}}, lang.Unit{Package: ".", Test: "test_use", Ran: []lang.Block{{File: "calc.toy", From: 9, To: 9}}}
	k := standsFor{log: filepath.Join(t.TempDir(), "asked.log"), answer: map[lang.Line]lang.Stand{{File: "calc.toy", Line: 5}: {Lines: []lang.Line{{File: "calc.toy", Line: 9}}}}}
	cov := lang.CoverageMap{Units: []lang.Unit{add, use}, Packages: map[string]string{".": "."}}

	plans, problem := FullPlans(toddignore.VCS, k, runner.LoadConfig(), root, map[string]string{}, []lang.Mutant{ran, stands}, cov)

	if problem != "" || len(plans) != 2 || len(plans[0].Among) != 1 || plans[0].Among[0].Test != "test_add" || len(plans[1].Among) != 1 || plans[1].Among[0].Test != "test_use" || plans[0].Alone != nil {
		t.Errorf("plans %+v, problem %q; want test_add for %s, test_use for %s, no killer first", plans, problem, ran.ID, stands.ID)
	}
}
