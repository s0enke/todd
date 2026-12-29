package mutation

import (
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// SetBy plans each listed mutant against its own covering tests from the
// selection's map (#1094, #1362), in place of the listing: test_add alone
// ran the mutant's line, so it runs at test_add's limit.
func TestSetByPlansFromTheSelectionsMap(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	var got lang.PassOneRun
	dir := t.TempDir()
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, filepath.Join(dir, "argvs")}, filepath.Join(dir, "log"), "echo 7 > pre"}
	l := listedPassOne{preparingPassOne{base, selectingRun{resolveRun{script: "printf 'e e1\\n' > report"}}}, "@@ -2 +2 @@\n-\techo $(($1 + $2))\n+:\n", &got}
	cov := lang.CoverageMap{Units: []lang.Unit{
		{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}}, Elapsed: time.Second},
		{Package: ".", Test: "test_sub", Ran: []lang.Block{{File: "calc.toy", From: 5, To: 5}}, Elapsed: time.Second},
	}, Packages: map[string]string{".": "."}}
	tr := testsRunning{Language: l, script: "printf 'e wrapper\\n' > report"}
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, PassOne: true}

	if _, problem := setByAnswering(l, BoundSelection(testruntest.MapOf(cov), tr, c, root, nil, SelectionFacts{}), c, parseStatus("e"), root, ".", nil, []string{"add"}); problem != "" {
		t.Fatal(problem)
	}

	want := []lang.PassOneMutant{{Mutant: lang.Mutant{File: "calc.toy", Line: 2, Mutator: "statement/remove", Diff: "@@ -2 +2 @@\n-\techo $(($1 + $2))\n+:\n", ID: "L1"}, Tests: []string{"test_add"}, Limit: 12 * time.Second}}
	if got.Listing != nil || !reflect.DeepEqual(got.Mutants, want) {
		t.Errorf("listing %q, mutants %+v; want no listing, mutants %+v", got.Listing, got.Mutants, want)
	}
}
