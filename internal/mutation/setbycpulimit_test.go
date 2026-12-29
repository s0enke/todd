package mutation

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// SetBy sends the helper the CPU limit of the selection's choice beside its
// wall limit (#1439): test_add alone ran add, so the run's CPU limit comes
// from test_add's CPU time in the map.
func TestSetBySendsTheChoicesCPULimit(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"})
	var got lang.PassOneRun
	dir := t.TempDir()
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, filepath.Join(dir, "argvs")}, filepath.Join(dir, "log"), "echo 7 > pre"}
	l := listedPassOne{preparingPassOne{base, selectingRun{resolveRun{script: "printf 'e e1\\n' > report"}}}, "@@ -2 +2 @@\n-\techo $(($1 + $2))\n+:\n", &got}
	add := lang.Unit{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}}, Elapsed: time.Second, CPU: 3 * time.Second}
	cov := lang.CoverageMap{Units: []lang.Unit{
		add,
		{Package: ".", Test: "test_sub", Ran: []lang.Block{{File: "calc.toy", From: 5, To: 5}}, Elapsed: time.Second, CPU: 5 * time.Second},
	}, Packages: map[string]string{".": "."}}
	tr := testsRunning{Language: l, script: "printf 'e wrapper\\n' > report"}
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, PassOne: true}

	if _, problem := setByAnswering(l, BoundSelection(testruntest.MapOf(cov), tr, c, root, nil, SelectionFacts{}), c, parseStatus("e"), root, ".", nil, []string{"add"}); problem != "" {
		t.Fatal(problem)
	}

	if want := runner.CPULimit([]lang.Unit{add}); want == 0 || got.CPULimit != want {
		t.Errorf("CPU limit %s, want test_add's %s", got.CPULimit, want)
	}
}
