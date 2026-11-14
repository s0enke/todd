package refactor

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// chancy is scripted whose run with the add mutant, before the edit, fails
// only while once is missing, and makes it: a catch by chance under load,
// which a run again does not repeat. Each test reports its own package.
type chancy struct {
	scripted
	once string
}

func (k chancy) UnitsCommand(_ func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	argv := []string{"sh", "-c", `once=$1; mark=$2; shift 2; a=pass
if grep -rqF --include='*_test.go' -- "$mark" .; then :; elif [ "$(grep -c 'a - b' calc.go)" = 2 ] && [ ! -e "$once" ]; then touch "$once"; a=fail; fi
while [ $# -gt 0 ]; do printf '{"Action":"run","Package":"%s","Test":"%s"}\n{"Action":"%s","Package":"%s","Test":"%s"}\n' "$1" "$2" "$a" "$1" "$2"; shift 2; done`, "sh", k.once, mark}
	for _, u := range units {
		argv = append(argv, u.Package, u.Test)
	}
	return argv
}

func (k chancy) FirstFailureCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	return k.UnitsCommand(limit, units)
}

// #410's rerun of a lost mutant confirms mutago's kill (Q89, #549): it
// takes no stored run, so a catch by chance in an earlier check does not
// stand in the next.
func TestRerunLostTakesNoStoredRun(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"go.mod": module, "calc.go": calc, "calc_test.go": tests})
	k := chancy{scripted: scripted{log: filepath.Join(t.TempDir(), "runs")}, once: filepath.Join(t.TempDir(), "once")}
	cfg := runner.LoadConfig()
	cfg.TestTimeout = 10 * time.Second
	cfg.Cache, cfg.Outcomes = t.TempDir(), &runner.OutcomeCache{Lang: k, Root: root}
	missed, was := map[lang.Mutant]bool{add: true}, map[lang.Mutant]bool{add: true}

	first, _ := rerunLost(k, cfg, root, ".", missed, was)
	next, _ := rerunLost(k, cfg, root, ".", missed, was)

	if !first[add] || next[add] {
		t.Errorf("kept %v, then %v; want add by chance, then not", first, next)
	}
}

// A test-only package's lost mutant counts only once the unit that caught
// it before the edit, run alone, catches it again (Q89, #549).
func TestTestOnlyRefactorCaughtByChanceBefore(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"go.mod": module, "calc.go": calc, "calc_test.go": tests, "e2e/e2e_test.go": e2e, "e2e/README": "end to end\n"})
	k := chancy{
		scripted: scripted{named: green, cov: covE2E, after: report(t, "escaped", add), log: filepath.Join(t.TempDir(), "runs")},
		once:     filepath.Join(t.TempDir(), "once"),
	}
	cfg := runner.LoadConfig()
	cfg.TestTimeout = 10 * time.Second
	cfg.Base = "HEAD"

	got := Of(k, cfg, root, "e2e/e2e_test.go", e2eWorded)

	if got.Verdict != "allow" || got.Cause != "refactor" {
		t.Errorf("got %s %q (%s), want allow refactor: the catch before the edit was by chance", got.Verdict, got.Cause, got.Reason)
	}
}
