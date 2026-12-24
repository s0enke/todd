package mutation

import (
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// A run of every function (nil funcs) with a map plans each listed mutant
// against its own covering tests too (#1094): test_add alone ran the
// mutant's line, so it runs at test_add's limit. The run itself still names
// no tests: a mutant no test covers runs every test of the package.
func TestSetByPlansTheRunOfEveryFunction(t *testing.T) {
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

	if _, problem := setByAnswering(l, NewSelection(tr, c, root, SelectionFacts{Map: cov}), c, parseStatus("e"), root, ".", nil, nil); problem != "" {
		t.Fatal(problem)
	}

	want := []lang.PassOneMutant{{Mutant: lang.Mutant{File: "calc.toy", Line: 2, Mutator: "statement/remove", Diff: "@@ -2 +2 @@\n-\techo $(($1 + $2))\n+:\n", ID: "L1"}, Tests: []string{"test_add"}, Limit: 12 * time.Second}}
	if got.Listing != nil || got.Tests != nil || !reflect.DeepEqual(got.Mutants, want) {
		t.Errorf("listing %q, tests %q, mutants %+v; want no listing, no tests, mutants %+v", got.Listing, got.Tests, got.Mutants, want)
	}
}
