package refactor

import (
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runwire"
)

// toyPlanned is toyHelped as a lang.Partitioner. So todd lists the mutants for
// the helper and plans each one against its own tests.
type toyPlanned struct {
	toyHelped
	plans *linePlans
}

func (toyPlanned) Parts(_ []byte, n int) ([]map[string]string, error) {
	return make([]map[string]string, n), nil
}

func (toyPlanned) Part(argv []string) []string { return argv }

func (k toyPlanned) PassOneFor(run lang.PassOneRun) lang.Language {
	k.plans.add(run.Mutants)
	return toyPlannedRun{run: run}
}

// linePlans are the tests of each plan for a mutant, by the line of the mutant.
type linePlans struct {
	mu sync.Mutex
	of map[int][][]string
}

func (p *linePlans) add(mutants []lang.PassOneMutant) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, m := range mutants {
		p.of[m.Mutant.Line] = append(p.of[m.Mutant.Line], m.Tests)
	}
}

// toyPlannedRun runs each planned mutant against the tests of its plan only.
type toyPlannedRun struct {
	toyHelped
	run lang.PassOneRun
}

// eachPlanned is a bash script. Its arguments: the report, the length of one
// run's argv, then for each mutant its "<file> <line>" and the argv of its run.
// It keeps from each run the records of that mutant.
const eachPlanned = `report=$1 n=$2 all=$1.all
shift 2
: > "$all"
while [ $# -gt 0 ]; do
	at=$1
	shift
	"${@:1:$n}"
	grep "^[a-z]* $at " "$report" >> "$all"
	shift "$n"
done
mv "$all" "$report"`

func (r toyPlannedRun) Mutation(dir string, funcs []string) ([]string, string) {
	var runs []string
	n, report := 0, ""
	for _, m := range r.run.Mutants {
		var argv []string
		argv, report = r.TestsMutation(dir, funcs, m.Tests, 0)
		n = len(argv)
		runs = append(append(runs, m.Mutant.File+" "+strconv.Itoa(m.Mutant.Line)), argv...)
	}
	return append([]string{"bash", "-c", eachPlanned, "bash", report, strconv.Itoa(n)}, runs...), report
}

// The helper runs a mutant only against the tests that ran its line in the tree
// after the edit (#2127). With the lines from before the edit, the mutant of
// sub runs against test_ops, which no longer checks it: a deny.
func TestOfPlansAMovedCheckOnTheTreeAfterTheEdit(t *testing.T) {
	both, neg := helpedAdd+" && "+helpedSub, [2]string{"test_neg", helpedNeg}
	for name, tc := range map[string]struct{ edit, test string }{
		"a check moves into another test": {
			helpedTests([2]string{"test_ops", helpedAdd}, [2]string{"test_neg", helpedNeg + " && " + helpedSub}), "test_neg",
		},
		"a test is renamed": {helpedTests([2]string{"test_add_and_sub", both}, neg), "test_add_and_sub"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{
				"calc.toy": helpedCalc, "calc_test.toy": helpedTests([2]string{"test_ops", both}, neg),
			})
			c := headConfig()
			c.PassOne, c.Metrics = true, filepath.Join(t.TempDir(), "metrics.jsonl")
			plans := &linePlans{of: map[int][][]string{}}

			got := OfGated(runwire.Broker, runwire.Kept, git.Adapter{}, toyPlanned{plans: plans}, c, root, "calc_test.toy", tc.edit, judge.State{Result: lang.Green}, nil)

			if got.Verdict != "allow" || got.Cause != "refactor" {
				t.Errorf("got %+v, want allow refactor", got)
			}
			wantHelped(t, c.Metrics)
			const sub = 5 // the line of the body of sub
			if !slices.ContainsFunc(plans.of[sub], func(tests []string) bool { return slices.Equal(tests, []string{tc.test}) }) {
				t.Errorf("the plans of the mutant of sub are %q, want one of only %s", plans.of[sub], tc.test)
			}
		})
	}
}
