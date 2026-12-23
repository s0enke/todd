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

// answeredPassOne is a recordingPassOne whose mutation runs, of every test and
// of some, name the report file its reruns alone write.
type answeredPassOne struct{ recordingPassOne }

func (answeredPassOne) Mutation(string, []string) ([]string, string) {
	return []string{"true"}, "report"
}

func (answeredPassOne) TestsMutation(string, []string, []string, time.Duration) ([]string, string) {
	return []string{"true"}, "report"
}

// A mutant run on the pass-one helper path starts its first mutant with no
// prepare run when the test run port's answer has a pass and a time for each
// of its tests (#1790): the helper's run is checked and gets its limits by
// Q84's rule, and so do the reruns alone, the helper's of t1 and the
// mutator's of u1. A run of some tests, as on a removal step, looks only at
// those, so a red one beside them neither stops it nor is asked for again.
// An answer that cannot stand for the prepare run keeps it: the time limit
// then comes from its timed run, and the pass 1 run line says why.
func TestSetByAskingInPlaceOfThePrepareRun(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	tree := map[string]string{"calc.toy": "add() {\n\techo 5\n}\n"}
	add := lang.Unit{Package: ".", Test: "test_add", Elapsed: 3 * time.Second, CPU: time.Second}
	sub := lang.Unit{Package: ".", Test: "test_sub", Elapsed: 4 * time.Second, CPU: 2 * time.Second}
	red := lang.Unit{Package: ".", Test: "test_sub", Elapsed: 4 * time.Second, CPU: 2 * time.Second, Failed: true}
	of := func(units ...lang.Unit) lang.CoverageMap {
		return lang.CoverageMap{Packages: map[string]string{".": "."}, Units: units}
	}
	asked := []testrun.MapQ{{Root: root, Files: tree}}
	for _, tc := range []struct {
		name     string
		facts    SelectionFacts
		answer   testrun.MapA
		asked    []testrun.MapQ
		prepares bool
		why      any
		tests    []string
		limit    time.Duration
		cpu      time.Duration
	}{
		{"every test passes", SelectionFacts{}, testrun.MapA{Map: of(add, sub)}, asked, false, nil, nil, 24 * time.Second, 16 * time.Second},
		{"a removal step beside a red test", SelectionFacts{Map: of(add, red), Passing: []lang.UnitID{{".", "test_add"}}}, testrun.MapA{Map: of(add, red)}, asked, false, nil, []string{"test_add"}, 16 * time.Second, 12 * time.Second},
		{"the port has a problem", SelectionFacts{}, testrun.MapA{Problem: "exit 1"}, asked, true, "no map: exit 1", nil, 10 * time.Second, 0},
		{"the selection has a map problem", SelectionFacts{MapProblem: "exit 2"}, testrun.MapA{Map: of(add, sub)}, nil, true, "no map: exit 2", nil, 10 * time.Second, 0},
		{"no unit of the package", SelectionFacts{}, testrun.MapA{Map: of()}, asked, true, "no test of . in the answer", nil, 10 * time.Second, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			log := filepath.Join(dir, "log")
			base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, filepath.Join(dir, "argvs")}, log, "echo 7 > pre"}
			var runs []lang.PassOneRun
			var reruns []lang.MutationRun
			l := answeredPassOne{recordingPassOne{deferringPassOne{preparingPassOne{base, nil}, &runs}, &reruns}}
			c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, PassOne: true, Exec: runner.Exec{Metrics: filepath.Join(dir, "metrics.jsonl")}}
			port := &testruntest.Maps{A: tc.answer}

			set, _, problem := setByAsking(port, git.Adapter{}, l, NewSelection(l, c, root, tc.facts), c, parseStatus("e"), root, ".", tree, nil)

			wantE1AndT1(t, problem, set)
			if !reflect.DeepEqual(port.Asked, tc.asked) {
				t.Errorf("asked %+v, want %+v", port.Asked, tc.asked)
			}
			if _, err := os.Stat(log); os.IsNotExist(err) == tc.prepares {
				t.Errorf("the prepare run's log: %v; want one: %v", err, tc.prepares)
			}
			if len(runs) != 2 || runs[1].Reruns != "alone" {
				t.Fatalf("helper runs %+v; want the package's, then t1's rerun alone", runs)
			}
			for _, run := range runs {
				if !run.Checked || !reflect.DeepEqual(run.Tests, tc.tests) || run.Limit != tc.limit || run.CPULimit != tc.cpu {
					t.Errorf("helper run (reruns %q) checked %v, tests %v, limits %v and %v; want checked, %v, %v and %v", run.Reruns, run.Checked, run.Tests, run.Limit, run.CPULimit, tc.tests, tc.limit, tc.cpu)
				}
			}
			alone := mutatorsAlone(reruns)
			if len(alone) != 1 || alone[0].Mutant != "u1" || alone[0].Limit != tc.limit || (alone[0].Prepared != nil) != tc.prepares {
				t.Errorf("reruns alone %+v; want u1's at %v, with the prepare run's file: %v", alone, tc.limit, tc.prepares)
			}
			lines := preambleRunLines(t, c.Metrics)
			if len(lines) != 1 || lines[0]["path"] != "helper" || (lines[0]["preamble ms"] != nil) != tc.prepares || lines[0]["preamble why"] != tc.why {
				t.Errorf("pass 1 run lines %v; want one of the helper, prepared: %v, why %v", lines, tc.prepares, tc.why)
			}
		})
	}
}

func wantE1AndT1(t *testing.T, problem string, set map[lang.Mutant]bool) {
	if problem != "" || !reflect.DeepEqual(setIDs(set), []string{"e1", "t1"}) {
		t.Errorf("set %v, problem %q; want e1 and t1, none", setIDs(set), problem)
	}
}

// mutatorsAlone are those of the mutator's runs that rerun one mutant alone.
func mutatorsAlone(reruns []lang.MutationRun) []lang.MutationRun {
	var alone []lang.MutationRun
	for _, run := range reruns {
		if run.Mutant != "" {
			alone = append(alone, run)
		}
	}
	return alone
}
