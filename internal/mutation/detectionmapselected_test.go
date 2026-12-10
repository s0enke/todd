package mutation

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// narrowed is mapped whose mutation run runs only some of the package's
// tests, as a selecting mutator's does: none of them detects sub's mutant.
type narrowed struct{ mapped }

func (n narrowed) Mutation(pkg string, funcs []string) ([]string, string) {
	k := n.mapped
	k.escaped = map[string][]lang.Mutant{"add": k.escaped["add"], "sub": k.killed["sub"]}
	k.killed = map[string][]lang.Mutant{"add": nil, "sub": nil}
	return k.Mutation(pkg, funcs)
}

// A pass one stored from a run of only some tests is no answer for a run of
// all the package's tests on the same tree (#1237): the store is keyed by
// the run that ran, so the second run misses it and runs.
func TestPassOneMappedSelectedRunIsNoUnselectedAnswer(t *testing.T) {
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
	targets := map[string]cycle.Target{".": {Funcs: []string{"add", "sub"}}}
	all := func(lang.Mutant) bool { return true }
	cfg.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}
	if _, problem := PassOneMapped(targets, k, narrowed{k}, cfg, root, map[string]string{}, all); problem != "" {
		t.Fatal(problem)
	}
	cfg.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}

	left, problem := PassOneMapped(targets, k, k, cfg, root, map[string]string{}, all)

	b, _ := os.ReadFile(k.log)
	if runs := strings.Fields(string(b)); problem != "" || !slices.Equal(left, []lang.Mutant{add}) || len(runs) != 2 {
		t.Errorf("got %v, runs %v, problem %q; want [%v] from a second run", left, runs, problem, add)
	}
}
