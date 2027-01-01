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
// of its tests (#1790): the helper's run gets its limits by
// Q84's rule, and so do the reruns alone, the helper's of t1 and the
// mutator's of u1. A run of some tests, as on a removal step, looks only at
// those, so a red one beside them neither stops it nor is asked for again.
// A selection with no CPU limit of its own takes the answer's (#1791).
func TestSetByAskingInPlaceOfThePrepareRun(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	tree := map[string]string{"calc.toy": "add() {\n\techo 5\n}\n"}
	add := lang.Unit{Package: ".", Test: "test_add", Elapsed: 3 * time.Second, CPU: time.Second}
	noCPU := lang.Unit{Package: ".", Test: "test_add", Elapsed: 3 * time.Second}
	sub := lang.Unit{Package: ".", Test: "test_sub", Elapsed: 4 * time.Second, CPU: 2 * time.Second}
	red := lang.Unit{Package: ".", Test: "test_sub", Elapsed: 4 * time.Second, CPU: 2 * time.Second, Failed: true}
	of := func(units ...lang.Unit) lang.CoverageMap {
		return lang.CoverageMap{Packages: map[string]string{".": "."}, Units: units}
	}
	asked := []testrun.MapQ{{Root: root, Files: tree}}
	for _, tc := range []struct {
		name   string
		cov    lang.CoverageMap
		facts  SelectionFacts
		answer testrun.MapA
		asked  []testrun.MapQ
		tests  []string
		limit  time.Duration
		cpu    time.Duration
	}{
		{"every test passes", lang.CoverageMap{}, SelectionFacts{}, testrun.MapA{Map: of(add, sub)}, asked, nil, 24 * time.Second, 16 * time.Second},
		{"a removal step beside a red test", of(add, red), SelectionFacts{Passing: []lang.UnitID{{".", "test_add"}}}, testrun.MapA{Map: of(add, red)}, asked, []string{"test_add"}, 16 * time.Second, 12 * time.Second},
		{"the selection has no CPU time", of(noCPU, red), SelectionFacts{Passing: []lang.UnitID{{".", "test_add"}}}, testrun.MapA{Map: of(add, red)}, asked, []string{"test_add"}, 16 * time.Second, 12 * time.Second},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			log := filepath.Join(dir, "log")
			base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, filepath.Join(dir, "argvs")}, log, "echo 7 > pre"}
			var runs []lang.PassOneRun
			var reruns []lang.MutationRun
			l := answeredPassOne{recordingPassOne{deferringPassOne{preparingPassOne{base, nil}, &runs}, &reruns}}
			var heard domaineventtest.Memory
			c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, PassOne: true, Exec: runner.Exec{Events: &heard}}
			port := &testruntest.Maps{A: tc.answer}

			set, problem := setByAsking(nil, port, git.Adapter{}, l, BoundSelection(testruntest.MapOf(tc.cov), l, c, root, tree, tc.facts), c, parseStatus("e"), root, ".", tree, nil)

			wantE1AndT1(t, problem, set)
			if !reflect.DeepEqual(port.Asked, tc.asked) {
				t.Errorf("asked %+v, want %+v", port.Asked, tc.asked)
			}
			if b, _ := os.ReadFile(log); prepareRan(b) {
				t.Errorf("the prepare run's log: %q; want no prepare run", b)
			}
			if len(runs) != 2 || runs[1].Reruns != "alone" {
				t.Fatalf("helper runs %+v; want the package's, then t1's rerun alone", runs)
			}
			for _, run := range runs {
				if !reflect.DeepEqual(run.Tests, tc.tests) || run.Limit != tc.limit || run.CPULimit != tc.cpu {
					t.Errorf("helper run (reruns %q) tests %v, limits %v and %v; want %v, %v and %v", run.Reruns, run.Tests, run.Limit, run.CPULimit, tc.tests, tc.limit, tc.cpu)
				}
			}
			alone := mutatorsAlone(reruns)
			if len(alone) != 1 || alone[0].Mutant != "u1" || alone[0].Limit != tc.limit {
				t.Errorf("reruns alone %+v; want u1's at %v", alone, tc.limit)
			}
			planned := plannedRuns(t, &heard)
			if len(planned) != 1 || planned[0].Path != "helper" || planned[0].Preamble != nil || planned[0].PreambleWhy != "" {
				t.Errorf("planned runs %+v; want one of the helper, with no preamble", planned)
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
