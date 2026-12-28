package mutation

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// A test that fails in the coverage run and plainly, on the tree of the
// check, stops a whole-package mutant run (#1789): the helper does not run.
// On disk the test passes, so the plain run has the files of the check.
func TestSetByAskingStopsOnATestThatFailsPlainly(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      toolRoot["calc.toy"],
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	dir := t.TempDir()
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, filepath.Join(dir, "argvs")}, filepath.Join(dir, "log"), "echo 7 > pre"}
	var runs []lang.PassOneRun
	l := askingPassOne{preparingPassOne{base, resolveRun{script: "printf 'e e1\\nk k1\\n' > report"}}, &runs}
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, PassOne: true}
	units := []lang.Unit{{Package: ".", Test: "test_add", CPU: time.Second, Failed: true}}
	port := &testruntest.Maps{A: testrun.MapA{Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: units}, Ran: units}}
	files := map[string]string{"calc.toy": "add() {\n\techo 6\n}\n"}

	set, problem := setByAsking(nil, port, git.Adapter{}, l, plainSelection(l, c, root), c, parseStatus("e"), root, ".", files, nil)

	if want := "todd: the tests of . fail unmutated"; problem != want || len(set) != 0 || len(runs) != 0 {
		t.Errorf("set %v, %d helper runs, problem %q; want none, none, %q", setIDs(set), len(runs), problem, want)
	}
}
