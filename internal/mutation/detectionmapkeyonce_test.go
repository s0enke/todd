package mutation

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// counted is mapped whose mutation runs of one function it counts: a
// selecting mutator may load the coverage map for each.
type counted struct {
	mapped
	single *int
}

func (c counted) Mutation(pkg string, funcs []string) ([]string, string) {
	if len(funcs) == 1 {
		*c.single++
	}
	return c.mapped.Mutation(pkg, funcs)
}

// A function's key is the mutator's run of it alone, asked once per pass one
// (#1237, roborev 522): the store reads and writes it more than once.
func TestPassOneMappedAsksEachKeyOnce(t *testing.T) {
	add := removed("calc.toy", 2, "\techo $(($1 + $2))")
	sub := removed("calc.toy", 5, "\techo $(($1 - $2))")
	calc := "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	tests := ". ./calc.toy\ntest_add() {\n\t:\n}\ntest_sub() {\n\t:\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": calc, "calc_test.toy": tests})
	k := mapped{
		killed:  map[string][]lang.Mutant{"add": nil, "sub": {sub}},
		escaped: map[string][]lang.Mutant{"add": {add}},
		log:     filepath.Join(t.TempDir(), "runs"),
	}
	cfg := runner.LoadConfig()
	cfg.TestTimeout, cfg.Cache = 10*time.Second, t.TempDir()
	cfg.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}
	asked := 0

	_, problem := PassOneMapped(map[string]cycle.Target{".": {Funcs: []string{"add", "sub"}}}, k, counted{k, &asked}, cfg, root, map[string]string{}, func(lang.Mutant) bool { return true })

	if problem != "" || asked != 2 {
		t.Errorf("asked %d keys, problem %q; want 2, one per function", asked, problem)
	}
}
