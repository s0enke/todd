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

// TestSetPassOneCoveredPlanProblem through SetBy (#1362): a plan whose
// standing lines todd cannot tell is SetBy's problem, and the helper does
// not run (#1094).
func TestSetByPassOneCoveredPlanProblem(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, toolRoot)
	var got lang.PassOneRun
	dir := t.TempDir()
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, filepath.Join(dir, "argvs")}, filepath.Join(dir, "log"), "echo 7 > pre"}
	l := unansweredPassOne{listedPassOne{preparingPassOne{base, selectingRun{resolveRun{script: "printf 'e e1\\n' > report"}}}, "@@ -2 +2 @@\n-\techo $(($1 + $2))\n+:\n", &got}, filepath.Join(dir, "asked.log")}
	cov := lang.CoverageMap{Units: []lang.Unit{
		{Package: ".", Test: "test_sub", Ran: []lang.Block{{File: "calc.toy", From: 5, To: 5}}, Elapsed: time.Second},
	}, Packages: map[string]string{".": "."}}
	tr := testsRunning{Language: l, script: "printf 'e wrapper\\n' > report"}
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, PassOne: true}

	_, problem := setByAnswering(l, BoundSelection(testruntest.MapOf(cov), tr, c, root, nil, SelectionFacts{}), c, parseStatus("e"), root, ".", nil, []string{"add"})

	if problem == "" || got.Mutated != nil {
		t.Errorf("problem %q, helper sent %+v; want a problem and no helper run", problem, got)
	}
}

// TestSetPassOneUnmappedRunSendsTheListing through SetBy (#1362): a
// selection without a map sends the helper the listing, as before #1094.
func TestSetByPassOneUnmappedRunSendsTheListing(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	var got lang.PassOneRun
	dir := t.TempDir()
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, filepath.Join(dir, "argvs")}, filepath.Join(dir, "log"), "echo 7 > pre"}
	l := listedPassOne{preparingPassOne{base, selectingRun{resolveRun{script: "printf 'e e1\\n' > report"}}}, "@@ -2 +2 @@\n-\techo $(($1 + $2))\n+:\n", &got}
	tr := testsRunning{Language: l, script: "printf 'e wrapper\\n' > report"}
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, PassOne: true}

	if _, problem := setByAnswering(l, plainSelection(tr, c, root), c, parseStatus("e"), root, ".", nil, []string{"add"}); problem != "" {
		t.Fatal(problem)
	}

	if got.Listing == nil || got.Mutants != nil {
		t.Errorf("listing %q, mutants %+v; want the listing alone", got.Listing, got.Mutants)
	}
}
