package runner

import (
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
	"github.com/s0enke/todd/internal/testrun"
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
	// An empty value is the default, not malformed; TODD_METRICS names the
	// metrics file.
	if e := ConfigFrom([]string{"TODD_TEST_TIMEOUT=", "TODD_METRICS=/tmp/m.jsonl"}); e.TestTimeout != 5*time.Minute || e.Bad != nil || e.Metrics != "/tmp/m.jsonl" {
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

// The cached map stays on the lines of the code it maps (#211): after add
// grew, a unit kept from the first map still points into sub, so a change
// to sub re-runs test_sub.
func TestCoverageMapFollowsMovedLines(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	calc := func(add, sub string) string {
		return "add() {\n" + add + "}\nsub() {\n" + sub + "}\n"
	}
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      calc("\techo $(($1 + $2))\n", "\techo $(($1 - $2))\n"),
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\ntest_sub() {\n\t[ \"$(sub 3 2)\" = 1 ]\n}\n",
	})
	grown := "\ts=$1\n\ts=$((s + $2))\n\techo $s\n" // add: lines 1-5, sub: 6-8
	l, c := toy.Toy{}, LoadConfig()

	var m lang.CoverageMap
	for _, files := range []map[string]string{
		nil,
		{"calc.toy": calc(grown, "\techo $(($1 - $2))\n")},
		{"calc.toy": calc(grown, "\techo $(($1 - $2 - 0))\n")},
	} {
		var problem string
		if m, problem = testrun.UnitsMap(Maps(Kept, git.Adapter{}, l, c), root, files); problem != "" {
			t.Fatal(problem)
		}
	}

	sub := false
	for _, u := range m.Units {
		for _, b := range u.Ran {
			if u.Test == "test_sub" && b.File != "calc_test.toy" { // its own lines may show too (#224)
				sub = true
				if b.From < 6 || b.To > 8 {
					t.Errorf("test_sub ran calc.toy %d-%d, want lines of sub (6-8)", b.From, b.To)
				}
			}
		}
	}
	if !sub {
		t.Errorf("no test_sub in the map: %v", m.Units)
	}
}

// A data set renamed in a test whose body alone changed leaves the map with
// the test's re-run (#227): its old unit would keep its old coverage, and
// its failure.
func TestCoverageMapDropsRenamedDataSet(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	test := func(set string) string {
		return ". ./calc.toy\ntest_add() {\n\tfor set in " + set + " pos; do [ \"$(add 2 3)\" = 5 ]; done\n}\n"
	}
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": test("neg"),
	})
	l, c := setsToy{}, LoadConfig()
	if _, problem := testrun.UnitsMap(Maps(Kept, git.Adapter{}, l, c), root, nil); problem != "" {
		t.Fatal(problem)
	}

	m, problem := testrun.UnitsMap(Maps(Kept, git.Adapter{}, l, c), root, map[string]string{"calc_test.toy": test("minus")})

	if problem != "" {
		t.Fatal(problem)
	}
	got := map[string]bool{}
	for _, u := range m.Units {
		got[u.Test] = true
	}
	if len(m.Units) != 2 || !got["test_add/minus"] || !got["test_add/pos"] {
		t.Errorf("units %v, want test_add/minus and test_add/pos", m.Units)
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

// setsToy is toy whose coverage map run gives test_add a data set for each
// set its loop names in calc_test.toy, as a Go test's subtests are (#227).
type setsToy struct{ toy.Toy }

func (setsToy) Units(time.Duration, []lang.Unit) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"bash", "-c", `for s in $(sed -n 's/.*for set in \([^;]*\);.*/\1/p' calc_test.toy); do echo "pass test_add/$s"; done`}}
}

// sleeps is toy whose unit runs outlast a short test timeout.
type sleeps struct{ toy.Toy }

func (sleeps) UnitsCommand(func([]lang.Unit) time.Duration, []lang.Unit) []string {
	return []string{"sleep", "30"}
}
