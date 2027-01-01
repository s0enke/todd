package mutation

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// Two checks of one tree by the pass-one helper: each asks once for the
// report (#1596), and the helper starts only without a stored one. Only a
// report that reads is stored.
func TestSetByAsksOnceForTheReportOfTheHelper(t *testing.T) {
	for name, tc := range map[string]struct {
		report  string
		problem string
		confirm bool // the second check is a confirmation run
		asked   []string
		paths   []string // the path in the line of each check
	}{
		"stored":             {"e e1", "", false, []string{"miss pass-one helper fp", "hit pass-one helper fp"}, []string{"helper", "wrapper"}},
		"does not read":      {"bad", "todd could not read the mutation report (every mutant errored)", false, []string{"miss pass-one helper fp", "miss pass-one helper fp"}, []string{"helper", "helper"}},
		"a confirmation run": {"e e1", "", true, []string{"miss pass-one helper fp"}, []string{"helper", "helper"}},
	} {
		t.Run(name, func(t *testing.T) {
			root := fixture.Committed(t, toolRoot)
			l := preparingPassOne{preparing{}, resolveRun{script: "echo '" + tc.report + "' > report"}}
			var heard domaineventtest.Memory
			c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, PassOne: true, Cache: t.TempDir()}
			c.Metrics, c.Events = filepath.Join(t.TempDir(), "metrics.jsonl"), &heard
			for _, confirm := range []bool{false, tc.confirm} {
				c.Confirm = confirm
				c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
				parsed := 0
				parse := func(b []byte) ([]lang.Mutant, error) {
					parsed++
					return parseStatus("e")(b)
				}

				set, problem := setByAnswering(l, plainSelection(l, c, root), c, parse, root, ".", nil, []string{"A"})

				if problem != tc.problem || (problem == "" && !slices.Equal(setIDs(set), []string{"e1"})) || parsed != 1 {
					t.Errorf("set %v, problem %q, parsed %d times; want e1 or the problem %q, parsed once", setIDs(set), problem, parsed, tc.problem)
				}
			}

			if got := reportsAsked(&heard); !slices.Equal(got, tc.asked) {
				t.Errorf("asked %q, want %q", got, tc.asked)
			}
			var paths []string
			for _, line := range preambleRunLines(t, c.Metrics) {
				paths = append(paths, line["path"].(string))
			}
			if !slices.Equal(paths, tc.paths) {
				t.Errorf("paths %q, want %q", paths, tc.paths)
			}
		})
	}
}

// The report of a run in part (#2135) answers only for a run that is spared
// the same: its key ends with the hash of [{"calc.toy:6":true},null].
func TestSetByAsksOnceForTheReportOfAHelperRunInPart(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // the user's cache on macOS
	root := fixture.Committed(t, map[string]string{"calc.toy": spareCalc, "calc_test.toy": spareTests})
	made := []string{}
	l := sparing{cut: "never", runs: &made}
	var heard domaineventtest.Memory
	c := runner.LoadConfig()
	c.TestTimeout, c.MutationTimeout, c.PassOne, c.Cache = time.Minute, time.Minute, true, t.TempDir()
	c.Events = &heard
	part := spared{kept: map[string]bool{"calc.toy:6": true}}
	for _, tc := range []struct {
		sp   spared
		left int // mutants that no test caught
	}{{part, 2}, {part, 2}, {spared{}, 3}, {part, 3}} {
		c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}

		set, problem := setBySparing(tc.sp, nil, runwire.Broker.For(git.Adapter{}, l, c), git.Adapter{}, l, plainSelection(l, c, root), c, l.ParseSurvivors, root, ".", nil, []string{"add", "sub"})

		if problem != "" || len(set) != tc.left {
			t.Errorf("spared %v: set %v, problem %q; want %d mutants", tc.sp, set, problem, tc.left)
		}
	}

	inPart := "spared 035e41aff013db9dd794df7408ec44fe648211444c5a7376f4216020e6b9bb2b"
	whole := "pass-one helper " + l.PassOneFingerprint()
	if got, want := reportsAsked(&heard), []string{"miss " + inPart, "hit " + inPart, "miss " + whole, "hit " + whole}; !slices.Equal(got, want) || len(made) != 2 {
		t.Errorf("asked %q with the runs %q; want %q and two runs", got, made, want)
	}
}
