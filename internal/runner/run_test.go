package runner

import (
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
)

// ConfigFrom reads the config from KEY=VALUE pairs instead of the process
// env (#174): in-process checks in parallel each get their own.
func TestConfigFrom(t *testing.T) {
	c := ConfigFrom([]string{"TODD_TEST_TIMEOUT=7s", "TODD_MUTATION_TIMEOUT=3s", "TODD_EXEC=env X=1", "TODD_DEADLINE=8s", "TODD_CACHE=/srv/todd-cache"})
	if c.TestTimeout != "7s" || c.MutationTimeout != "3s" || c.ExecPrefix != "env X=1" || c.Deadline != "8s" || c.Cache != "/srv/todd-cache" || len(c.Env) != 0 {
		t.Errorf("got %+v", c)
	}
	// 9m: below the plugin's 600 s hook timeout (TestProjectHooksMatchPluginHooks).
	if d := ConfigFrom(nil); d.TestTimeout != "5m" || d.MutationTimeout != "4m" || d.ExecPrefix != "" || d.Deadline != "9m" {
		t.Errorf("defaults: got %+v", d)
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

// The cached map stays on the lines of the code it maps (#211): after Add
// grew, a unit kept from the first map still points into Sub, so a change
// to Sub re-runs TestSub.
func TestCoverageMapFollowsMovedLines(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	calc := func(add, sub string) string {
		return "package calc\n\nfunc Add(a, b int) int {\n" + add + "}\n\nfunc Sub(a, b int) int {\n" + sub + "}\n"
	}
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      calc("\treturn a + b\n", "\treturn a - b\n"),
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n\nfunc TestSub(t *testing.T) {\n\tif Sub(3, 2) != 1 {\n\t\tt.Fatal(\"want 1\")\n\t}\n}\n",
	})
	grown := "\ts := a\n\ts += b\n\treturn s\n" // Add: lines 3-7, Sub: 9-11
	l, c := golang.Go{}, LoadConfig()

	var m lang.CoverageMap
	for _, files := range []map[string]string{
		nil,
		{"calc.go": calc(grown, "\treturn a - b\n")},
		{"calc.go": calc(grown, "\treturn a - b - 0\n")},
	} {
		var problem string
		if m, problem = UnitsMap(l, c, root, files); problem != "" {
			t.Fatal(problem)
		}
	}

	sub := false
	for _, u := range m.Units {
		for _, b := range u.Ran {
			if u.Test == "TestSub" && b.File != "calc_test.go" { // its own lines may show too (#224)
				sub = true
				if b.From < 9 || b.To > 11 {
					t.Errorf("TestSub ran calc.go %d-%d, want lines of Sub (9-11)", b.From, b.To)
				}
			}
		}
	}
	if !sub {
		t.Errorf("no TestSub in the map: %v", m.Units)
	}
}

// A data set renamed in a test whose body alone changed leaves the map with
// the test's re-run (#227): its old unit would keep its old coverage, and
// its failure.
func TestCoverageMapDropsRenamedDataSet(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	test := func(set string) string {
		return "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tfor _, name := range []string{\"" + set + "\", \"pos\"} {\n\t\tt.Run(name, func(t *testing.T) {\n\t\t\tif Add(2, 3) != 5 {\n\t\t\t\tt.Fatal(\"want 5\")\n\t\t\t}\n\t\t})\n\t}\n}\n"
	}
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n\nfunc Add(a, b int) int { return a + b }\n",
		"calc_test.go": test("neg"),
	})
	l, c := golang.Go{}, LoadConfig()
	if _, problem := UnitsMap(l, c, root, nil); problem != "" {
		t.Fatal(problem)
	}

	m, problem := UnitsMap(l, c, root, map[string]string{"calc_test.go": test("minus")})

	if problem != "" {
		t.Fatal(problem)
	}
	got := map[string]bool{}
	for _, u := range m.Units {
		got[u.Test] = true
	}
	if len(m.Units) != 2 || !got["TestAdd/minus"] || !got["TestAdd/pos"] {
		t.Errorf("units %v, want TestAdd/minus and TestAdd/pos", m.Units)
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
		r, cause, _, _ := RerunTimeout(func() (lang.Result, string, map[[2]string]bool, string) {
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
	if r, _, _, _ := RerunTimeout(func() (lang.Result, string, map[[2]string]bool, string) {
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
			RerunTimeout(func() (lang.Result, string, map[[2]string]bool, string) {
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
	c.TestTimeout = "1s"
	c.Until = time.Now().Add(time.Second) // the check's deadline kills it, not the 10 s watchdog grace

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
	for _, c := range []struct {
		name  string
		l     lang.Language
		first bool
		want  []string
	}{
		{"every test", golang.Go{}, false, golang.Go{}.UnitsCommand("1m", units)},
		{"first failure", golang.Go{}, true, golang.Go{}.FirstFailureCommand("1m", units)},
		{"language without it", plain{golang.Go{}}, true, golang.Go{}.UnitsCommand("1m", units)},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := UnitsCommand(c.l, Config{FirstFailure: c.first}, "1m", units); !slices.Equal(got, c.want) {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}

// TestUnitsCommandFirstFailure for UnitsCommandD (#522's expand step).
func TestUnitsCommandDFirstFailure(t *testing.T) {
	units := []lang.Unit{{Package: "p", Test: "TestP"}}
	minute := func([]lang.Unit) time.Duration { return time.Minute }
	for _, c := range []struct {
		name  string
		l     lang.Language
		first bool
		want  []string
	}{
		{"every test", golang.Go{}, false, golang.Go{}.UnitsCommandD(minute, units)},
		{"first failure", golang.Go{}, true, golang.Go{}.FirstFailureCommandD(minute, units)},
		{"language without it", plain{golang.Go{}}, true, golang.Go{}.UnitsCommandD(minute, units)},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := UnitsCommandD(c.l, Config{FirstFailure: c.first}, minute, units); !slices.Equal(got, c.want) {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}

// plain is a language with only the methods of lang.Language.
type plain struct{ lang.Language }

// sleeps is Go whose unit runs outlast a short test timeout.
type sleeps struct{ golang.Go }

func (sleeps) UnitsCommand(string, []lang.Unit) []string { return []string{"sleep", "30"} }

func (sleeps) UnitsCommandD(func([]lang.Unit) time.Duration, []lang.Unit) []string {
	return []string{"sleep", "30"}
}
