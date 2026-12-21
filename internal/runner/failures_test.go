package runner

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// commanded is toy whose every test run is argv. Its fingerprint lets a
// check store its runs (outcomes.Fingerprinter), as Go's does.
type commanded struct {
	toy.Toy
	argv []string
}

func (k commanded) TestCommand(time.Duration) []string { return k.argv }

func (k commanded) UnitsCommand(func([]lang.Unit) time.Duration, []lang.Unit) []string {
	return k.argv
}

func (k commanded) FirstFailureCommand(func([]lang.Unit) time.Duration, []lang.Unit) []string {
	return k.argv
}

func (commanded) Fingerprint() []string { return []string{"echo", "commanded"} }

// A run that fails has no result: never green, whatever a caller makes of
// it (a mutant's run reads a problem as not green). Its problem says what
// to check: the exec prefix for a command that printed nothing, the
// toolchain for one that could not start (here: no dir to run in).
func TestFailedRunsHaveNoResult(t *testing.T) {
	t.Parallel()
	var none lang.Result
	c := ConfigFrom(nil)
	for name, run := range map[string]struct {
		argv       []string
		dir, check string
	}{
		"exits without output": {[]string{"sh", "-c", "exit 3"}, t.TempDir(), "check TODD_EXEC"},
		"does not start":       {[]string{"true"}, filepath.Join(t.TempDir(), "missing"), "check that the toolchain is installed"},
	} {
		r, _, _, problem := Tests(commanded{argv: run.argv}, c, run.dir, nil)
		if r != none || !strings.Contains(problem, run.check) {
			t.Errorf("%s: Tests got %v, problem %q; want no result and %q", name, r, problem, run.check)
		}
		r, _, _, err := RunTests(commanded{argv: run.argv}, c, run.dir, nil)
		if r != none || err == nil {
			t.Errorf("%s: RunTests got %v, error %v; want no result and an error", name, r, err)
		}
	}
}

// Without a shadow copy, a run of units runs nothing: it is a problem.
func TestUnitsRunWithoutShadowCopy(t *testing.T) {
	t.Parallel()
	missing := filepath.Join(t.TempDir(), "missing")

	if _, _, _, problem := UnitsRunBy(git.Adapter{}, commanded{argv: []string{"true"}}, ConfigFrom(nil), missing, nil, []lang.Unit{{Package: ".", Test: "test_p"}}); problem == "" {
		t.Error("want a problem")
	}
}

// Past the check's deadline a run of units starts no command.
func TestUnitsRunPastDeadlineRunsNothing(t *testing.T) {
	t.Parallel()
	mark := filepath.Join(t.TempDir(), "ran")
	c := ConfigFrom(nil)
	c.Until = time.Now().Add(-time.Second)

	_, _, _, problem := UnitsRunBy(git.Adapter{}, commanded{argv: []string{"touch", mark}}, c, fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"}), nil, []lang.Unit{{Package: ".", Test: "test_p"}})

	if _, err := os.Stat(mark); problem == "" || err == nil {
		t.Errorf("problem %q, ran: %v; want a problem and no run", problem, err == nil)
	}
}

// UnitsResult is the run's result and each unit's.
func TestUnitsResult(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	c := LoadConfig()
	c.TestTimeout = time.Minute

	r, results, problem := UnitsResult(git.Adapter{}, toy.Toy{}, c, root, nil, []lang.Unit{{Package: ".", Test: "test_add"}})

	if r != lang.Green || !results[lang.UnitID{".", "test_add"}] || problem != "" {
		t.Errorf("got %v, units %v, problem %q; want green, test_add passed", r, results, problem)
	}
}

// A hit in the outcome store is logged as a stored run.
func TestStoredUnitsLogsHit(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
	l := commanded{argv: []string{"echo", "pass test_p"}}
	c := ConfigFrom(nil)
	c.Cache = t.TempDir()
	c.Outcomes = &OutcomeCache{Lang: l, Root: root}
	units := []lang.Unit{{Package: ".", Test: "test_p"}}
	UnitsOutcome(git.Adapter{}, l, c, root, nil, units)     // stores its outcome
	c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl") // the hit's lines only

	_, ok := StoredUnits(git.Adapter{}, l, c, nil, units)

	b, _ := os.ReadFile(c.Metrics) // no file: no line
	var msgs []string
	for d := json.NewDecoder(bytes.NewReader(b)); d.More(); {
		var line struct{ Msg string }
		if err := d.Decode(&line); err != nil {
			t.Fatal(err)
		}
		msgs = append(msgs, line.Msg)
	}
	if !ok || !slices.Contains(msgs, "stored run") {
		t.Errorf("hit %v, log %v; want a hit logged as a stored run", ok, msgs)
	}
}

// VendorOf is the vendor folder of an adapter that has one, else none.
func TestVendorOf(t *testing.T) {
	t.Parallel()
	if got := VendorOf(fixture.Vendoring{}); !slices.Equal(got, []string{"vendor"}) {
		t.Errorf("vendoring: got %q, want [vendor]", got)
	}
	if got := VendorOf(toy.Toy{}); got != nil {
		t.Errorf("toy: got %q, want none", got)
	}
}
