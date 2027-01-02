package runner

import (
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
)

// ConfigFrom reads the config from KEY=VALUE pairs instead of the process
// env (#174): in-process checks in parallel each get their own.
func TestConfigFrom(t *testing.T) {
	c := ConfigFrom([]string{"TODD_TEST_TIMEOUT=7s", "TODD_MUTATION_TIMEOUT=3s", "TODD_EXEC=env X=1", "TODD_DEADLINE=8s", "TODD_CACHE=/srv/todd-cache"})
	if c.TestTimeout != 7*time.Second || c.MutationTimeout != 3*time.Second || c.ExecPrefix != "env X=1" || c.Deadline != 8*time.Second || c.Cache != "/srv/todd-cache" || len(c.Env) != 0 || c.Bad != nil {
		t.Errorf("got %+v", c)
	}
	// 9m: below the plugin's 600 s hook timeout (TestProjectHooksMatchPluginHooks).
	if d := ConfigFrom(nil); d.TestTimeout != 5*time.Minute || d.MutationTimeout != 4*time.Minute || d.ExecPrefix != "" || d.Deadline != 9*time.Minute {
		t.Errorf("defaults: got %+v", d)
	}
	// A value that is no duration keeps its default; the check denies it (#523).
	if b := ConfigFrom([]string{"TODD_TEST_TIMEOUT=soon", "TODD_MUTATION_TIMEOUT=soon", "TODD_DEADLINE=soon"}); b.TestTimeout != 5*time.Minute || b.MutationTimeout != 4*time.Minute || b.Deadline != 9*time.Minute || b.Bad == nil {
		t.Errorf("malformed: got %+v, want the defaults and Bad", b)
	}
	// An empty value is the default, not malformed. TODD_METRICS is for the log
	// adapter: no command gets it (#1888).
	if e := ConfigFrom([]string{"TODD_TEST_TIMEOUT=", "TODD_METRICS=/tmp/m.jsonl"}); e.TestTimeout != 5*time.Minute || e.Bad != nil || len(e.Env) != 0 {
		t.Errorf("empty value and metrics: got %+v", e)
	}
}

// Other pairs go to every tool run, e.g. a marker file a fixture's test
// writes.
func TestConfigFromPassesOtherEnvToTools(t *testing.T) {
	c := ConfigFrom([]string{"MARK=hello"})

	out, _, _, err := c.RunWithin(t.TempDir(), 10*time.Second, []string{"sh", "-c", "echo $MARK"})

	if err != nil || string(out) != "hello\n" {
		t.Errorf("got %q, %v, want \"hello\\n\"", out, err)
	}
}

// A mutant run that times out may only have been slow under load (#397): it
// runs once more, alone, and that run's result stands. A mutant that hangs
// times out again and stays caught.
func TestTimeoutRunsAgainAlone(t *testing.T) {
	for _, tc := range []struct {
		name         string
		again, want  lang.Result
		cause, wantC string
	}{
		{"slow under load", lang.Green, lang.Green, "", ""},
		{"hangs", lang.Amber, lang.Amber, "timeout", "timeout"},
	} {
		calls := 0
		r, cause, _, _ := RerunTimeout(func() (lang.Result, string, map[lang.UnitID]bool, string) {
			calls++
			if calls == 1 {
				return lang.Amber, "timeout", nil, ""
			}
			return tc.again, tc.cause, nil, ""
		})
		if r != tc.want || cause != tc.wantC || calls != 2 {
			t.Errorf("%s: got %v %q after %d runs, want %v %q after 2", tc.name, r, cause, calls, tc.want, tc.wantC)
		}
	}

	calls := 0
	if r, _, _, _ := RerunTimeout(func() (lang.Result, string, map[lang.UnitID]bool, string) {
		calls++
		return lang.Red, "", nil, ""
	}); r != lang.Red || calls != 1 {
		t.Errorf("a run that did not time out: got %v after %d runs, want red after 1", r, calls)
	}

	var running, most atomic.Int32
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			first := true
			RerunTimeout(func() (lang.Result, string, map[lang.UnitID]bool, string) {
				n := running.Add(1)
				defer running.Add(-1)
				if !first && n > most.Load() {
					most.Store(n)
				}
				time.Sleep(10 * time.Millisecond)
				if first {
					first = false
					return lang.Amber, "timeout", nil, ""
				}
				return lang.Green, "", nil, ""
			})
		}()
	}
	wg.Wait()
	if most.Load() != 1 {
		t.Errorf("a rerun ran beside %d other runs, want alone", most.Load()-1)
	}
}

// A run the exec prefix kills at the test timeout is amber "timeout",
// whatever its output parses as: the cause the reruns (#397) and the
// outcome store (#349) read.
func TestRunTestsKilledAtTimeoutIsTimeout(t *testing.T) {
	t.Parallel()
	c := LoadConfig()
	c.TestTimeout = time.Second
	c.After = toytest.FireNow // the limit fires at once (#1081)

	r, cause, _, err := RunTests(sleeps{}, c, t.TempDir(), []lang.Unit{{Package: "p", Test: "TestP"}})

	if err != nil || r != lang.Amber || cause != "timeout" {
		t.Errorf("got %v %q, err %v; want amber \"timeout\"", r, cause, err)
	}
}

// A run of units stops at the first failing test only if the config asks
// for it and the language can (Q80); before and after an edit every test
// runs.
func TestUnitsCommandFirstFailure(t *testing.T) {
	units := []lang.Unit{{Package: "p", Test: "TestP"}}
	minute := func([]lang.Unit) time.Duration { return time.Minute }
	for _, c := range []struct {
		name  string
		l     lang.Language
		first bool
		want  []string
	}{
		{"every test", failFast{}, false, failFast{}.UnitsCommand(minute, units)},
		{"first failure", failFast{}, true, failFast{}.FirstFailureCommand(minute, units)},
		{"language without it", plain{failFast{}}, true, failFast{}.UnitsCommand(minute, units)},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := UnitsCommand(c.l, Config{FirstFailure: c.first}, minute, units); !slices.Equal(got, c.want) {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}

// plain is a language with only the methods of lang.Language.
type plain struct{ lang.Language }

// failFast is toy with a run of units that stops at the first failing
// test (lang.FailFast), as Go's does: here toy's run, marked.
type failFast struct{ toy.Toy }

func (k failFast) FirstFailureCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	return append([]string{"first-failure"}, k.UnitsCommand(limit, units)...)
}

// sleeps is toy whose unit runs outlast a short test timeout.
type sleeps struct{ toy.Toy }

func (sleeps) UnitsCommand(func([]lang.Unit) time.Duration, []lang.Unit) []string {
	return []string{"sleep", "30"}
}
