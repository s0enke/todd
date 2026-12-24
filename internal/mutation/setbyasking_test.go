package mutation

import (
	"os"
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

// askingPassOne is a preparingPassOne that keeps each run its helper gets.
type askingPassOne struct {
	preparingPassOne
	runs *[]lang.PassOneRun
}

func (p askingPassOne) PassOneFor(run lang.PassOneRun) lang.Language {
	*p.runs = append(*p.runs, run)
	return p.preparingPassOne.PassOneFor(run)
}

// A whole-package mutant run asks the test run port for the unmutated
// results of its tests, on the tree of the check without what diff mode adds
// (#1789). A green answer gives the helper's run its CPU limit by Q84's rule;
// a stored report asks nothing. A failed result stops the run before any
// command, with no mutant detected or survived.
func TestSetByAskingForTheUnmutatedResults(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	tree := map[string]string{"calc.toy": "add() {\n\techo 5\n}\n"}
	extended := map[string]string{"calc.toy": tree["calc.toy"], ".todd-base/calc.toy": toolRoot["calc.toy"], ".todd-new": ""}
	for _, tc := range []struct {
		name    string
		failed  bool
		problem string
		cpu     []time.Duration // of each helper run
		set     []string
	}{
		{"green", false, "", []time.Duration{16 * time.Second}, []string{"e1"}},
		{"one failed", true, "todd: the tests of . fail unmutated", nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			log := filepath.Join(dir, "log")
			base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, filepath.Join(dir, "argvs")}, log, "echo 7 > pre"}
			var runs []lang.PassOneRun
			l := askingPassOne{preparingPassOne{base, resolveRun{script: "printf 'e e1\\nk k1\\n' > report"}}, &runs}
			c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, PassOne: true, Cache: t.TempDir()}
			c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
			units := []lang.Unit{{Package: ".", Test: "test_add", Elapsed: time.Second, CPU: time.Second}, {Package: ".", Test: "test_sub", Elapsed: time.Second, CPU: 2 * time.Second, Failed: tc.failed}}
			port := &testruntest.Maps{A: testrun.MapA{Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: units}, Ran: units}}
			ask := func() (map[lang.Mutant]bool, []byte, string) {
				return setByAsking(port, git.Adapter{}, l, plainSelection(l, c, root), c, parseStatus("e"), root, ".", extended, nil)
			}

			set, own, problem := ask()

			if problem != tc.problem || own != nil || !reflect.DeepEqual(setIDs(set), tc.set) {
				t.Errorf("set %v, report %q, problem %q; want %v, none, %q", setIDs(set), own, problem, tc.set, tc.problem)
			}
			var cpu []time.Duration
			for _, run := range runs {
				cpu = append(cpu, run.CPULimit)
			}
			if !reflect.DeepEqual(cpu, tc.cpu) {
				t.Errorf("helper runs with CPU limits %v, want %v", cpu, tc.cpu)
			}
			if _, err := os.Stat(log); !os.IsNotExist(err) {
				t.Errorf("the prepare run's log: %v; want none", err)
			}
			if tc.problem == "" {
				if _, _, problem := ask(); problem != "" {
					t.Error(problem)
				}
			}
			if want := []testrun.MapQ{{Root: root, Files: tree}}; !reflect.DeepEqual(port.Asked, want) {
				t.Errorf("asked %+v, want %+v once, none for the stored report", port.Asked, want)
			}
		})
	}
}
