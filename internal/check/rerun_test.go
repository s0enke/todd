package check

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/runner"
)

// hangCalc is a project whose mutant hangs: without i++ the loop never ends.
var hangCalc = map[string]string{
	"go.mod":       "module example.com/calc\n\ngo 1.24\n",
	"calc.go":      "package calc\n\nfunc Mul(a, n int) int {\n\ts := 0\n\ti := 0\n\tfor i < n {\n\t\ts += a\n\t\ti++\n\t}\n\treturn s\n}\n",
	"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestMul(t *testing.T) {\n\tif Mul(2, 3) != 6 {\n\t\tt.Fatal(\"want 6\")\n\t}\n}\n",
}

var hang = lang.Mutant{File: "calc.go", Line: 8, Mutator: "statement/remove", Diff: "@@ -8 +8 @@\n-\t\ti++\n+\t\t_ = i\n"}

// failedRuns counts the tool runs in metrics file path that exited non-zero.
func failedRuns(t *testing.T, path string) int {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	n := 0
	for d := json.NewDecoder(f); d.More(); {
		var rec struct {
			Msg  string
			Exit int
		}
		if err := d.Decode(&rec); err != nil {
			t.Fatal(err)
		}
		if rec.Msg == "tool run" && rec.Exit != 0 {
			n++
		}
	}
	return n
}

// hangs is Go whose unit runs report a timeout while the hang mutant is
// applied, so a rerun shows without a run that really hangs (#420). It
// keeps the timeout each run was given.
type hangs struct {
	golang.Go
	mu       *sync.Mutex
	timeouts *[]string
}

func (h hangs) UnitsCommand(timeout string, _ []lang.Unit) []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	*h.timeouts = append(*h.timeouts, timeout)
	return []string{"sh", "-c", "if grep -q '_ = i' calc.go; then echo hangs; exit 1; fi"}
}

func (hangs) Parse(stdout []byte) (lang.Result, string) {
	if string(stdout) == "hangs\n" {
		return lang.Amber, "timeout"
	}
	return lang.Green, ""
}

// A Q71 mutant run that times out runs again (#397): a hanging mutant
// meets its test twice and stays caught. Its runs stop at twice the
// unmutated run plus 10 s (#335), not at the test timeout.
func TestCaughtRerunsTimeout(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, hangCalc)
	c := runner.LoadConfig()
	c.TestTimeout = "7m"
	c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")
	var timeouts []string
	l := hangs{mu: &sync.Mutex{}, timeouts: &timeouts}

	got, problem := mutation.Caught(l, c, root, nil, []lang.Mutant{hang}, func(lang.Mutant) []lang.Unit {
		return []lang.Unit{{Package: "example.com/calc", Test: "TestMul"}}
	})

	if problem != "" || len(got) != 1 || !got[0] {
		t.Fatalf("caught %v, problem %q; want caught", got, problem)
	}
	if n := failedRuns(t, c.Metrics); n != 2 {
		t.Errorf("%d failed runs, want 2: the timeout and its rerun", n)
	}
	if len(timeouts) != 3 || timeouts[1] != timeouts[2] || timeouts[1] == "7m" {
		t.Errorf("timeouts %v, want the unmutated run's at 7m, then twice its time plus 10 s for the mutant and its rerun", timeouts)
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
		r, cause, _, _ := runner.RerunTimeout(func() (lang.Result, string, map[[2]string]bool, string) {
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
	if r, _, _, _ := runner.RerunTimeout(func() (lang.Result, string, map[[2]string]bool, string) {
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
			runner.RerunTimeout(func() (lang.Result, string, map[[2]string]bool, string) {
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

// A pass-2 run that times out runs again, alone (#397), and is not stored
// (#349, Q74): the next check runs it again. The hang mutant meets TestMul
// twice in each check and stays detected. A real kill at the
// timeout: TestRunTestsKilledAtTimeoutIsTimeout.
func TestPass2TimeoutRunsAgainUnstored(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, hangCalc)
	c := runner.LoadConfig()
	c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")
	c.Cache = t.TempDir()
	l := hangs{mu: &sync.Mutex{}, timeouts: &[]string{}}
	check := func() []lang.Mutant {
		c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root} // each check starts its own
		left, problem := mutation.SurvivingAllTests(l, c, root, map[string]string{"calc.go": hangCalc["calc.go"]}, []lang.Mutant{hang})
		if problem != "" {
			t.Fatal(problem)
		}
		return left
	}

	first := check()
	firstRuns := failedRuns(t, c.Metrics)
	second := check()

	if len(first) != 0 || len(second) != 0 {
		t.Errorf("survivors %v, then %v; want none: a hanging mutant counts as detected", first, second)
	}
	if firstRuns != 2 {
		t.Errorf("first check: %d failed runs, want 2: the timeout, then alone", firstRuns)
	}
	if n := failedRuns(t, c.Metrics); n != 4 {
		t.Errorf("%d failed runs in both checks, want 4: a timeout is not stored", n)
	}
}

// A pass-2 run whose mutant hangs stops at twice its tests' time in the
// coverage map plus 10 s (#390, #396), as Q71's runs do, not at the test
// timeout. It runs again alone (#397) and counts as detected.
func TestPass2HangStopsAtItsTestsTime(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, hangCalc)
	c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=7m"})
	var timeouts []string
	l := hangs{mu: &sync.Mutex{}, timeouts: &timeouts}

	left, problem := mutation.SurvivingAllTests(l, c, root, map[string]string{}, []lang.Mutant{hang})

	if problem != "" || len(left) != 0 {
		t.Fatalf("survivors %v, problem %q; want none: a hanging mutant counts as detected", left, problem)
	}
	if len(timeouts) != 2 || timeouts[0] != timeouts[1] {
		t.Fatalf("timeouts %v, want two equal ones: the run and its rerun alone", timeouts)
	}
	if d, err := time.ParseDuration(timeouts[0]); err != nil || d < 10*time.Second || d >= time.Minute {
		t.Errorf("runner timeout %q, want twice TestMul's mapped time plus 10 s, not the 7m test timeout", timeouts[0])
	}
}

// sleeps is Go whose unit runs outlast a short test timeout.
type sleeps struct{ golang.Go }

func (sleeps) UnitsCommand(string, []lang.Unit) []string { return []string{"sleep", "30"} }

// A run the exec prefix kills at the test timeout is amber "timeout",
// whatever its output parses as: the cause the reruns (#397) and the
// outcome store (#349) read.
func TestRunTestsKilledAtTimeoutIsTimeout(t *testing.T) {
	t.Parallel()
	c := runner.LoadConfig()
	c.TestTimeout = "1s"
	c.Until = time.Now().Add(time.Second) // the check's deadline kills it, not the 10 s watchdog grace

	r, cause, _, err := runner.RunTests(sleeps{}, c, t.TempDir(), []lang.Unit{{Package: "p", Test: "TestP"}})

	if err != nil || r != lang.Amber || cause != "timeout" {
		t.Errorf("got %v %q, err %v; want amber \"timeout\"", r, cause, err)
	}
}
