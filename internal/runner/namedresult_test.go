package runner

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
)

// askedNamed is toy whose named run notes the tests it is asked for, one line
// per run, and passes each but a stop_ test, which fails, and a slow_ test,
// which sleeps past a short timeout. Its fingerprint lets a check store its
// runs.
type askedNamed struct {
	toy.Toy
	asked string
}

func (k askedNamed) NamedTestsCommand(_ time.Duration, names []string) []string {
	argv := []string{"sh", "-c", `log=$1; shift; echo "$*" >> "$log"; for t; do case $t in stop_*) echo "fail $t";; slow_*) sleep 30;; *) echo "pass $t";; esac; done`, "sh", k.asked}
	return append(argv, names...)
}

func (askedNamed) Fingerprint() []string { return []string{"echo", "asked"} }

// failingNamed is askedNamed whose failed units read back the run's stdout, so
// a red run emits a TestFailed (#802).
type failingNamed struct{ askedNamed }

func (failingNamed) FailedOutput(stdout []byte) []lang.Failure {
	return []lang.Failure{{Package: ".", Test: "stop_a", Lines: []string{string(stdout)}}}
}

// NamedResult runs the tests of names through the per-tree store (Q88, #1040):
// the next run of the same tree takes each name's stored result and runs only
// the names without one, none if each has one, and logs a store hit. A green
// or red run stores each name's result; an amber run (a timeout) stores
// nothing, and a run that cannot start is a problem.
func TestNamedResultTakesStoredResults(t *testing.T) {
	for _, tc := range []struct {
		name          string
		first, second []string
		asked         []string // by the second run, one line per run
		result        lang.Result
	}{
		{"a name more", []string{"a", "b"}, []string{"a", "b", "c"}, []string{"c"}, lang.Green},
		{"each stored", []string{"a", "b"}, []string{"a", "b"}, nil, lang.Green},
		{"a failing name stored", []string{"stop_a", "b"}, []string{"stop_a", "b"}, nil, lang.Red},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_EXEC", "") // the tests run on the host
			root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
			k := askedNamed{asked: filepath.Join(t.TempDir(), "asked")}
			c := LoadConfig()
			c.Cache = t.TempDir()
			c.Outcomes = &OutcomeCache{Lang: k, Root: root}
			if _, _, problem := NamedResult(git.Adapter{}, k, c, root, nil, tc.first); problem != "" {
				t.Fatal(problem)
			}
			before := toytest.AskedLines(t, k.asked)
			c.Outcomes = &OutcomeCache{Lang: k, Root: root} // the next check, same tree
			var heard domaineventtest.Memory
			c.Events, c.Metrics = &heard, "" // no file that TODD_METRICS names

			r, _, problem := NamedResult(git.Adapter{}, k, c, root, nil, tc.second)

			asked := toytest.AskedLines(t, k.asked)[len(before):]
			hit := len(eventsOf[domainevent.StoreHits](&heard)) > 0
			if problem != "" || !slices.Equal(asked, tc.asked) || r != tc.result || !hit {
				t.Errorf("asked %q result %v hit %v problem %q; want %q %v a hit", asked, r, hit, problem, tc.asked, tc.result)
			}
		})
	}
}

// A run killed at the test timeout is amber and stores nothing; a run that
// cannot start is a problem (#1040).
func TestNamedResultTimeoutAndStartFailure(t *testing.T) {
	t.Setenv("TODD_EXEC", "") // the tests run on the host
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\t:\n}\n"})

	k := askedNamed{asked: filepath.Join(t.TempDir(), "asked")}
	c := LoadConfig()
	c.TestTimeout = time.Second
	fire := afterFileHas(t, k.asked, "slow_a") // the limit fires once the run asked for slow_a (#1081)
	var limits []time.Duration
	c.After = func(d time.Duration) <-chan time.Time {
		limits = append(limits, d)
		return fire(d)
	}
	r, cause, problem := NamedResult(git.Adapter{}, k, c, root, nil, []string{"slow_a"})
	if r != lang.Amber || cause != "timeout" || problem != "" {
		t.Errorf("timeout: got %v %q (problem %q), want amber timeout", r, cause, problem)
	}
	if !slices.Contains(limits, c.TestTimeout+watchdogGrace) {
		t.Errorf("limits %v; want the named run's at the test timeout %v plus the watchdog grace", limits, c.TestTimeout)
	}

	done := make(chan struct{})
	close(done)
	cancelled := LoadConfig()
	cancelled.Done = done
	if _, _, problem = NamedResult(git.Adapter{}, k, cancelled, root, nil, []string{"a"}); problem == "" {
		t.Error("a run stopped before it started: want a problem")
	}

	missing := filepath.Join(t.TempDir(), "gone")
	if _, _, problem = NamedResult(git.Adapter{}, k, LoadConfig(), missing, nil, []string{"a"}); problem == "" {
		t.Error("a root that cannot be copied: want a problem")
	}
}

// A red run logs what each failed unit printed (#802).
func TestNamedResultLogsItsFailures(t *testing.T) {
	t.Setenv("TODD_EXEC", "") // the tests run on the host
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\t:\n}\n"})
	k := failingNamed{askedNamed{asked: filepath.Join(t.TempDir(), "asked")}}
	c := LoadConfig()
	var heard domaineventtest.Memory
	c.Events, c.Metrics = &heard, "" // no file that TODD_METRICS names

	if _, _, problem := NamedResult(git.Adapter{}, k, c, root, nil, []string{"stop_a"}); problem != "" {
		t.Fatal(problem)
	}

	if len(eventsOf[domainevent.TestFailed](&heard)) == 0 {
		t.Error("a red named run: want a TestFailed")
	}
}
