package mutation

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// TestPassOneMappedMissesAreLogged through PassOneMappedBy (#1362): each
// function a detection map pass one misses emits one DetectionMapMissed event.
func TestPassOneMappedByMissesAreLogged(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	calc := "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": calc, "calc_test.toy": ". ./calc.toy\ntest_add() {\n\tadd 2 3\n}\n"})
	add := removed("calc.toy", 2, "\techo $(($1 + $2))")
	sub := removed("calc.toy", 5, "\techo $(($1 - $2))")
	k := mapped{killed: map[string][]lang.Mutant{"add": nil, "sub": {sub}}, escaped: map[string][]lang.Mutant{"add": {add}}, log: filepath.Join(t.TempDir(), "runs")}
	c := runner.LoadConfig()
	c.TestTimeout, c.Cache = 10*time.Second, t.TempDir()
	heard := hear(&c)
	var misses []int
	for range 2 {
		c.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}

		if _, problem := PassOneMappedBy(runwire.Broker, git.Adapter{}, map[string]cycle.Target{".": {Funcs: []string{"add", "sub"}}}, k, plainSelection(k, c, root), c, root, map[string]string{}, func(lang.Mutant) bool {
			return true
		}); problem != "" {
			t.Fatal(problem)
		}

		misses = append(misses, len(eventsOf[domainevent.DetectionMapMissed](heard)))
	}
	if misses[0] != 2 || misses[1] != 2 {
		t.Errorf("store misses after each check %v, want [2 2]", misses)
	}
}
