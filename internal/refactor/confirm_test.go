package refactor

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// chancy is scripted whose run with the add mutant fails only while once
// is missing, and makes it: a catch by chance under load, which a run
// again does not repeat.
type chancy struct {
	scripted
	once string
}

func (k chancy) UnitsCommand(_ func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	argv := []string{"sh", "-c", `once=$1; shift; a=pass; if [ "$(grep -c 'a - b' calc.go)" = 2 ] && [ ! -e "$once" ]; then touch "$once"; a=fail; fi
for t in "$@"; do printf '{"Action":"run","Package":"example.com/calc","Test":"%s"}\n{"Action":"%s","Package":"example.com/calc","Test":"%s"}\n' "$t" "$a" "$t"; done`, "sh", k.once}
	for _, u := range units {
		argv = append(argv, u.Test)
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
