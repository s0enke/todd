package mutation

import (
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// A mutant in a file the check did not edit is planned at its statement's
// line, read from the file on disk as applied reads it: an else meets the
// units that ran its if (#1094).
func TestFullPlansStatementFromDisk(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": "pick() {\n\tif [ \"$1\" ]; then\n\t\techo a\n\telse\n\t\techo b\n\tfi\n}\n"})
	m := lang.Mutant{ID: "m1", File: "calc.toy", Line: 4}
	unit := lang.Unit{Package: ".", Test: "test_pick", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}}}
	cov := lang.CoverageMap{Units: []lang.Unit{unit}, Packages: map[string]string{".": "."}}

	plans, problem := FullPlans(toddignore.VCS, toy.Toy{}, runner.LoadConfig(), root, map[string]string{}, []lang.Mutant{m}, cov)

	if problem != "" || len(plans) != 1 || len(plans[0].Among) != 1 || plans[0].Among[0].Test != "test_pick" {
		t.Errorf("plans %+v, problem %q; want test_pick, which ran the if of the else in %s", plans, problem, m.ID)
	}
}
