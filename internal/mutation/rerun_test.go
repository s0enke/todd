package mutation

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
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
// keeps the limit each run was given.
type hangs struct {
	golang.Go
	mu     *sync.Mutex
	limits *[]time.Duration
}

// UnitsCommand is UnitsCommandD at the limit timeout (#522's expand step).
func (h hangs) UnitsCommand(timeout string, units []lang.Unit) []string {
	d, _ := time.ParseDuration(timeout)
	return h.UnitsCommandD(func([]lang.Unit) time.Duration { return d }, units)
}

func (h hangs) UnitsCommandD(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	*h.limits = append(*h.limits, limit(units))
	return []string{"sh", "-c", "if grep -q '_ = i' calc.go; then echo hangs; exit 1; fi"}
}

// FirstFailureCommand is UnitsCommand: a run that stops at the first
// failing test hangs the same (Q80).
func (h hangs) FirstFailureCommand(timeout string, units []lang.Unit) []string {
	return h.UnitsCommand(timeout, units)
}

// FirstFailureCommandD is UnitsCommandD, as FirstFailureCommand.
func (h hangs) FirstFailureCommandD(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	return h.UnitsCommandD(limit, units)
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
	var limits []time.Duration
	l := hangs{mu: &sync.Mutex{}, limits: &limits}

	got, problem := Caught(l, c, root, nil, []lang.Mutant{hang}, func(lang.Mutant) []lang.Unit {
		return []lang.Unit{{Package: "example.com/calc", Test: "TestMul"}}
	})

	if problem != "" || len(got) != 1 || !got[0] {
		t.Fatalf("caught %v, problem %q; want caught", got, problem)
	}
	if n := failedRuns(t, c.Metrics); n != 2 {
		t.Errorf("%d failed runs, want 2: the timeout and its rerun", n)
	}
	if len(limits) != 3 || limits[1] != limits[2] || limits[1] == 7*time.Minute {
		t.Errorf("limits %v, want the unmutated run's at 7m, then twice its time plus 10 s for the mutant and its rerun", limits)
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
	l := hangs{mu: &sync.Mutex{}, limits: &[]time.Duration{}}
	check := func() []lang.Mutant {
		c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root} // each check starts its own
		left, problem := SurvivingAllTests(l, c, root, map[string]string{"calc.go": hangCalc["calc.go"]}, []lang.Mutant{hang})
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
	var limits []time.Duration
	l := hangs{mu: &sync.Mutex{}, limits: &limits}

	left, problem := SurvivingAllTests(l, c, root, map[string]string{}, []lang.Mutant{hang})

	if problem != "" || len(left) != 0 {
		t.Fatalf("survivors %v, problem %q; want none: a hanging mutant counts as detected", left, problem)
	}
	if len(limits) != 2 || limits[0] != limits[1] {
		t.Fatalf("limits %v, want two equal ones: the run and its rerun alone", limits)
	}
	if d := limits[0]; d < 10*time.Second || d >= time.Minute {
		t.Errorf("runner limit %v, want twice TestMul's mapped time plus 10 s, not the 7m test timeout", d)
	}
}
