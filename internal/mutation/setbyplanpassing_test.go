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

// SetBy plans each listed mutant only against the covering tests that pass
// (#1622): test_broken ran the mutant's line too, but it is not among the
// selection's passing units, so the helper runs the mutant against
// test_add alone.
func TestSetByPlansOnlyPassingTests(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	var got lang.PassOneRun
	dir := t.TempDir()
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, filepath.Join(dir, "argvs")}, filepath.Join(dir, "log"), "echo 7 > pre"}
	l := listedPassOne{preparingPassOne{base, selectingRun{resolveRun{script: "printf 'e e1\\n' > report"}}}, "@@ -2 +2 @@\n-\techo $(($1 + $2))\n+:\n", &got}
	cov := lang.CoverageMap{Units: []lang.Unit{
		{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}}, Elapsed: time.Second},
		{Package: ".", Test: "test_broken", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}}, Elapsed: time.Second},
	}, Packages: map[string]string{".": "."}}
	tr := testsRunning{Language: l, script: "printf 'e wrapper\\n' > report"}
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, PassOne: true}
	s := BoundSelection(testruntest.MapOf(cov), tr, c, root, nil, SelectionFacts{Passing: []lang.UnitID{{".", "test_add"}}})

	if _, problem := setByAnswering(l, s, c, parseStatus("e"), root, ".", nil, []string{"add"}); problem != "" {
		t.Fatal(problem)
	}

	if len(got.Mutants) != 1 || !reflect.DeepEqual(got.Mutants[0].Tests, []string{"test_add"}) {
		t.Errorf("mutants %+v; want one, against test_add alone", got.Mutants)
	}
}
