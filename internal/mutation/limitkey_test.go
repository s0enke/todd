package mutation

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// limited is mapped as a selecting mutator: its run of some tests carries
// their names and its limit in whole seconds, as Go's --todd-limit does.
type limited struct{ mapped }

func (l limited) TestsMutation(dir string, funcs, tests []string, limit time.Duration) ([]string, string) {
	argv, report := l.Mutation(dir, funcs)
	return append(argv, fmt.Sprintf("--todd-limit=%d", int(limit.Seconds())), "--todd-run="+strings.Join(tests, "|")), report
}

// A function's detection map answer is keyed on its run with the limit 0
// (#1743, Q84): a limit that moves by a second (23 s, then 22 s) takes
// the stored answer and runs nothing. Another test selection is still
// another answer (#1237).
func TestPassOneMappedByKeysNoLimit(t *testing.T) {
	for _, tc := range []struct {
		name    string
		elapsed time.Duration
		subRan  []lang.Block
		runs    int
	}{
		{"the limit moves by a second", 6 * time.Second, []lang.Block{{File: "calc.toy", From: 4, To: 6}}, 1},
		{"another selection", 6500 * time.Millisecond, []lang.Block{{File: "calc.toy", From: 1, To: 6}}, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if runs := limitKeyRuns(t, tc.elapsed, tc.subRan); runs != tc.runs {
				t.Errorf("%d mutation runs, want %d", runs, tc.runs)
			}
		})
	}
}

// limitKeyRuns are the mutation runs of two mapped pass ones of add on
// one tree: the first with test_add's map time 6.5 s, the second with
// elapsed and test_sub's run lines subRan.
func limitKeyRuns(t *testing.T, elapsed time.Duration, subRan []lang.Block) int {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	root, k, cfg, _, _ := mappedByStarted(t)
	l := limited{k}
	cov := func(add time.Duration, sub []lang.Block) lang.CoverageMap {
		return lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
			{Package: ".", Test: "test_add", Elapsed: add, Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}},
			{Package: ".", Test: "test_sub", Elapsed: 6500 * time.Millisecond, Ran: sub},
		}}
	}
	targets := map[string]cycle.Target{".": {Funcs: []string{"add"}}}
	all := func(lang.Mutant) bool { return true }
	for _, m := range []lang.CoverageMap{cov(6500*time.Millisecond, []lang.Block{{File: "calc.toy", From: 4, To: 6}}), cov(elapsed, subRan)} {
		cfg.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
		if _, problem := PassOneMappedBy(runwire.Broker, git.Adapter{}, targets, l, BoundSelection(testruntest.MapOf(m), l, cfg, root, nil, SelectionFacts{}), cfg, root, map[string]string{}, all); problem != "" {
			t.Fatal(problem)
		}
	}
	b, _ := os.ReadFile(k.log)
	return len(strings.Fields(string(b)))
}
