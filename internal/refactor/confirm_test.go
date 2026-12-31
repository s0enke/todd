package refactor

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// toyChancy is toyScripted whose run with the toyAdd mutant, before the
// edit, fails only while once is missing, and makes it: a catch by chance
// under load, which a run again does not repeat. Each test reports its own
// package.
type toyChancy struct {
	toyScripted
	once string
}

func (k toyChancy) UnitsCommand(_ func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	argv := []string{"sh", "-c", `once=$1; mark=$2; code=$3; shift 3; a=pass
if grep -rqF --include='*_test.toy' -- "$mark" .; then :; elif ! grep -qxF -- "$code" calc.toy && [ ! -e "$once" ]; then touch "$once"; a=fail; fi
while [ $# -gt 0 ]; do echo "$a $2 $1"; shift 2; done`, "sh", k.once, toyMark, toyAddLine}
	for _, u := range units {
		argv = append(argv, u.Package, u.Test)
	}
	return argv
}

func (k toyChancy) FirstFailureCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	return k.UnitsCommand(limit, units)
}

// #410's rerun of a lost mutant confirms mutago's kill (Q89, #549): it
// takes no stored run, so a catch by chance in an earlier check does not
// stand in the next.
func TestRerunLostTakesNoStoredRun(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests})
	k := toyChancy{toyScripted: toyScripted{log: filepath.Join(t.TempDir(), "runs")}, once: filepath.Join(t.TempDir(), "once")}
	cfg := runner.LoadConfig()
	cfg.TestTimeout = 10 * time.Second
	cfg.Cache, cfg.Outcomes = t.TempDir(), &runner.OutcomeCache{Lang: k, Root: root}
	missed, was := map[lang.Mutant]bool{toyAdd: true}, map[lang.Mutant]bool{toyAdd: true}

	first, _ := rerunLost(runwire.Broker, git.Adapter{}, k, cfg, root, ".", missed, was)
	next, _ := rerunLost(runwire.Broker, git.Adapter{}, k, cfg, root, ".", missed, was)

	if !first[toyAdd] || next[toyAdd] {
		t.Errorf("kept %v, then %v; want toyAdd by chance, then not", first, next)
	}
}

// A test-only package's lost mutant counts only once the unit that caught
// it before the edit, run alone, catches it again (Q89, #549).
func TestTestOnlyRefactorCaughtByChanceBefore(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests, "e2e/e2e_test.toy": toyE2E, "e2e/README": "end to end\n"})
	k := toyChancy{
		toyScripted: toyScripted{named: toyGreen, cov: toyCovE2E, after: toyReport("survived", toyAdd), log: filepath.Join(t.TempDir(), "runs")},
		once:        filepath.Join(t.TempDir(), "once"),
	}
	cfg := runner.LoadConfig()
	cfg.TestTimeout = 10 * time.Second
	cfg.Base = "HEAD"

	got := OfGated(runwire.Broker, runwire.Kept, git.Adapter{}, k, cfg, root, "e2e/e2e_test.toy", toyE2EWorded, judge.State{Result: lang.Green}, nil)

	if got.Verdict != "allow" || got.Cause != "refactor" {
		t.Errorf("got %s %q (%s), want allow refactor: the catch before the edit was by chance", got.Verdict, got.Cause, got.Reason)
	}
}
