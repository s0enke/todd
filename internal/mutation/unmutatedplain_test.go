package mutation

import (
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// A test that fails in the coverage run and passes plainly (#118) does not
// stop a whole-package mutant run (#1789): a plain run of the failed tests
// decides. The CPU time of its failed run makes no limit, so the helper's
// run gets none. A plain run that todd cannot do is the problem.
func TestSetByAskingSettlesAFailedResultPlainly(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      toolRoot["calc.toy"],
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	for _, tc := range []struct {
		name    string
		until   time.Time
		problem string
		cpu     []time.Duration // of each helper run
		set     []string
	}{
		{"passes plainly", time.Time{}, "", []time.Duration{0}, []string{"e1"}},
		{"no time for the plain run", time.Now().Add(-time.Second), "the check is past TODD_DEADLINE (1m0s)", nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, filepath.Join(dir, "argvs")}, filepath.Join(dir, "log"), "echo 7 > pre"}
			var runs []lang.PassOneRun
			l := askingPassOne{preparingPassOne{base, resolveRun{script: "printf 'e e1\\nk k1\\n' > report"}}, &runs}
			c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, PassOne: true, Deadline: time.Minute}
			c.Until = tc.until
			units := []lang.Unit{{Package: ".", Test: "test_add", CPU: time.Second, Failed: true}}
			port := &testruntest.Maps{A: testrun.MapA{Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: units}, Ran: units}}

			set, _, problem := setByAsking(port, git.Adapter{}, l, plainSelection(l, c, root), c, parseStatus("e"), root, ".", nil, nil)

			if problem != tc.problem || !reflect.DeepEqual(setIDs(set), tc.set) {
				t.Errorf("set %v, problem %q; want %v, %q", setIDs(set), problem, tc.set, tc.problem)
			}
			var cpu []time.Duration
			for _, run := range runs {
				cpu = append(cpu, run.CPULimit)
			}
			if !reflect.DeepEqual(cpu, tc.cpu) {
				t.Errorf("helper runs with CPU limits %v, want %v", cpu, tc.cpu)
			}
		})
	}
}
