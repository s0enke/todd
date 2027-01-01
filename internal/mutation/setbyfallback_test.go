package mutation

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// fallingBack is an askingPassOne whose mutator reports w1 escaped, so a set
// tells the wrapper's run from the helper's.
type fallingBack struct{ askingPassOne }

func (fallingBack) Mutation(string, []string) ([]string, string) {
	return []string{"sh", "-c", "printf 'e w1\\nk k1\\n' > report"}, "report"
}

func newFallingBack(dir string, runs *[]lang.PassOneRun) fallingBack {
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, filepath.Join(dir, "argvs")}, filepath.Join(dir, "log"), "echo 7 > pre"}
	return fallingBack{askingPassOne{preparingPassOne{base, resolveRun{script: "printf 'e e1\\nk k1\\n' > report"}}, runs}}
}

// A mutant run takes the pass-one helper only with an answer that has a
// pass, a time and a CPU time for each test (#1791). Any other answer gives
// the whole wrapper mode, with its prepare run and its own store key, and the
// planned run says why. So a later run with a usable answer runs the
// helper, and its stored report is then read before the port is asked.
func TestSetByAskingFallsBackToTheWrapper(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	of := func(units ...lang.Unit) testrun.MapA {
		return testrun.MapA{Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: units}}
	}
	usable := of(lang.Unit{Package: ".", Test: "test_add", Elapsed: time.Second, CPU: time.Second})
	for _, tc := range []struct {
		name    string
		problem string // the selection's; "": none
		answer  testrun.MapA
		asked   int
		why     string
	}{
		{"the port has a problem", "", testrun.MapA{Problem: "exit 1"}, 1, "no map: exit 1"},
		{"the selection has a map problem", "exit 2", usable, 0, "no map: exit 2"},
		{"no unit of the package", "", of(), 2, "no test of . in the answer"},
		{"a test has no CPU time", "", of(lang.Unit{Package: ".", Test: "test_add", Elapsed: time.Second}), 2, "a test has no CPU time in the answer"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			var runs []lang.PassOneRun
			l := newFallingBack(dir, &runs)
			var heard domaineventtest.Memory
			c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, PassOne: true, Cache: t.TempDir(), Exec: runner.Exec{Events: &heard}}
			c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
			set := func(port *testruntest.Maps, mapProblem, want string) {
				t.Helper()
				s := BoundSelection(&testruntest.Maps{A: testrun.MapA{Problem: mapProblem}}, l, c, root, nil, SelectionFacts{})
				got, problem := setByAsking(nil, port, git.Adapter{}, l, s, c, parseStatus("e"), root, ".", nil, nil)
				if problem != "" || !reflect.DeepEqual(setIDs(got), []string{want}) {
					t.Errorf("set %v, problem %q; want %s and none", setIDs(got), problem, want)
				}
			}
			port := &testruntest.Maps{A: tc.answer}

			set(port, tc.problem, "w1")

			b, _ := os.ReadFile(filepath.Join(dir, "log"))
			if len(port.Asked) != tc.asked || len(runs) != 0 || !prepareRan(b) {
				t.Errorf("asked %d times, helper runs %+v, prepare log %q; want %d, none and a prepare run", len(port.Asked), runs, b, tc.asked)
			}
			planned := plannedRuns(t, &heard)
			if len(planned) != 1 || planned[0].Path != "wrapper" || planned[0].PreambleWhy != tc.why {
				t.Errorf("planned runs %+v; want one of the wrapper, why %q", planned, tc.why)
			}

			set(&testruntest.Maps{A: usable}, "", "e1")
			if len(runs) != 1 {
				t.Errorf("helper runs %+v; want one, as the stored report is the wrapper's", runs)
			}

			again := &testruntest.Maps{A: tc.answer}
			set(again, tc.problem, "e1")
			if len(again.Asked) != 0 || len(runs) != 1 {
				t.Errorf("asked %+v, helper runs %+v; want the helper's stored report", again.Asked, runs)
			}
		})
	}
}
