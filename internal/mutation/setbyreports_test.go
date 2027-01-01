package mutation

import (
	"fmt"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// namedRun is a mutation run whose last argument is its functions. It reports
// the mutant of each one escaped, but its report does not read if it has the
// function bad.
type namedRun struct {
	lang.Language
	bad string
}

func (r namedRun) Mutation(_ string, funcs []string) ([]string, string) {
	script := "for f in $(echo $0 | tr , ' '); do [ $f = '" + r.bad + "' ] && echo bad > report && exit; echo \"e $f\" >> report; done"
	return []string{"sh", "-c", script, strings.Join(funcs, ",")}, "report"
}

// Each check parses each report once, a new one and a stored one (#1596): the
// detection map adds what its parse reads to its answer at each call.
func TestSetByParsesEachReportOnce(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	l, tool := resolving{}, namedRun{}
	c := runner.Config{MutationTimeout: time.Minute, Cache: t.TempDir()}
	for _, check := range []string{"new", "stored"} {
		c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
		var parsed []string
		parse := func(b []byte) ([]lang.Mutant, error) {
			parsed = append(parsed, string(b))
			return parseStatus("e")(b)
		}

		_, problem := SetBy(runwire.Broker, git.Adapter{}, l, plainSelection(tool, c, root), c, parse, root, ".", nil, []string{"A"})

		if want := []string{"e A\n"}; problem != "" || !slices.Equal(parsed, want) {
			t.Errorf("a %s report: parsed %q, problem %q; want %q", check, parsed, problem, want)
		}
	}
}

// A stored report that no longer reads is the problem of the check, and no run
// starts: also if an earlier run has no stored report (#1596).
func TestSetByStoredReportThatDoesNotReadIsTheProblem(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(2)) // two runs on any number of cores
	root := fixture.Committed(t, toolRoot)
	l, tool := resolving{}, namedRun{}
	c := runner.Config{MutationTimeout: time.Minute, Cache: t.TempDir()}
	setBy := func(parse func([]byte) ([]lang.Mutant, error), funcs ...string) string {
		c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
		_, problem := SetBy(runwire.Broker, git.Adapter{}, l, plainSelection(tool, c, root), c, parse, root, ".", nil, funcs)
		return problem
	}
	if problem := setBy(parseStatus("e"), "B"); problem != "" {
		t.Fatal(problem)
	}

	got := setBy(func(b []byte) ([]lang.Mutant, error) { return nil, fmt.Errorf("report %q", b) }, "A", "B")

	if want := `todd could not read the mutation report (report "e B\n")`; got != want {
		t.Errorf("problem %q, want %q", got, want)
	}
}

// Two checks of one tree by the mutation tool's own runs, one run for each
// function: each check asks once for the report of each run (#1596), and only
// the runs without a stored one start. Only a report that reads is stored, and
// none of a run after the first that does not read.
func TestSetByAsksOnceForTheReportOfEachRun(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(2)) // two runs on any number of cores
	both := []string{"A", "B"}
	for name, tc := range map[string]struct {
		first   []string // the functions of the first check; the second has both
		bad     string
		confirm bool // the second check is a confirmation run
		asked   []string
		stored  []float64 // the stored reports in the line of each check
	}{
		"each is stored":           {both, "", false, []string{"miss A", "miss B", "hit A", "hit B"}, []float64{0, 2}},
		"one is stored":            {[]string{"A"}, "", false, []string{"miss A", "hit A", "miss B"}, []float64{0, 1}},
		"the first does not read":  {both, "A", false, []string{"miss A", "miss B", "miss A", "miss B"}, []float64{0, 0}},
		"the second does not read": {both, "B", false, []string{"miss A", "miss B", "hit A", "miss B"}, []float64{0, 1}},
		"a confirmation run":       {both, "", true, []string{"miss A", "miss B"}, []float64{0, 0}},
	} {
		t.Run(name, func(t *testing.T) {
			root := fixture.Committed(t, toolRoot)
			l, tool := resolving{}, namedRun{bad: tc.bad}
			var heard domaineventtest.Memory
			c := runner.Config{MutationTimeout: time.Minute, Cache: t.TempDir()}
			c.Metrics, c.Events = filepath.Join(t.TempDir(), "metrics.jsonl"), &heard
			check := func(funcs []string) {
				t.Helper()
				c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
				set, problem := SetBy(runwire.Broker, git.Adapter{}, l, plainSelection(tool, c, root), c, parseStatus("e"), root, ".", nil, funcs)
				if tc.bad != "" {
					if problem != "todd could not read the mutation report (every mutant errored)" {
						t.Errorf("problem %q", problem)
					}
				} else if got := setIDs(set); problem != "" || !slices.Equal(got, funcs) {
					t.Errorf("survived %q, problem %q; want %q", got, problem, funcs)
				}
			}

			check(tc.first)
			c.Confirm = tc.confirm
			check(both)

			if got := reportsAsked(&heard); !slices.Equal(got, tc.asked) {
				t.Errorf("asked %q, want %q", got, tc.asked)
			}
			var stored []float64
			for _, line := range preambleRunLines(t, c.Metrics) {
				stored = append(stored, line["stored"].(float64))
			}
			if !slices.Equal(stored, tc.stored) {
				t.Errorf("stored %v, want %v", stored, tc.stored)
			}
		})
	}
}
