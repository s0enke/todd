package mutation

import (
	"cmp"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// mappedByStarted is a root of add and sub with two tests, mapped's run of
// it (test_add escapes add's mutant, sub's is killed) and a config with a
// store.
func mappedByStarted(t *testing.T) (root string, k mapped, cfg runner.Config, add, sub lang.Mutant) {
	t.Helper()
	add = removed("calc.toy", 2, "\techo $(($1 + $2))")
	sub = removed("calc.toy", 5, "\techo $(($1 - $2))")
	calc := "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	tests := ". ./calc.toy\ntest_add() {\n\t:\n}\ntest_sub() {\n\t:\n}\n"
	root = fixture.Committed(t, map[string]string{"calc.toy": calc, "calc_test.toy": tests})
	k = mapped{
		killed:  map[string][]lang.Mutant{"add": nil, "sub": {sub}},
		escaped: map[string][]lang.Mutant{"add": {add}},
		log:     filepath.Join(t.TempDir(), "runs"),
	}
	cfg = runner.LoadConfig()
	cfg.TestTimeout, cfg.Cache = 10*time.Second, t.TempDir()
	cfg.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}
	return root, k, cfg, add, sub
}

// TestPassOneMappedAsksEachKeyOnce through PassOneMappedBy (#1362): a
// function's key is the mutator's run of it alone, asked once per pass one
// (#1237).
func TestPassOneMappedByAsksEachKeyOnce(t *testing.T) {
	root, k, cfg, _, _ := mappedByStarted(t)
	asked := 0

	_, problem := PassOneMappedBy(runwire.Broker, git.Adapter{}, map[string]cycle.Target{".": {Funcs: []string{"add", "sub"}}}, k, plainSelection(counted{k, &asked}, cfg, root), cfg, root, map[string]string{}, func(lang.Mutant) bool {
		return true
	})

	if problem != "" || asked != 2 {
		t.Errorf("asked %d keys, problem %q; want 2, one per function", asked, problem)
	}
}

// TestPassOneMappedSelectedRunIsNoUnselectedAnswer and its converse through
// PassOneMappedBy (#1362): a pass one stored from a run of some of the
// package's tests is no answer for a run of all of them on the same tree,
// nor the other way round (#1237): the second run misses the store and runs.
func TestPassOneMappedByRunIsNoOtherRunsAnswer(t *testing.T) {
	for _, tc := range []struct {
		name          string
		first, second func(mapped) lang.Language
		want          func(add, sub lang.Mutant) []lang.Mutant
	}{
		{"selected, then all", func(k mapped) lang.Language { return narrowed{k} }, func(k mapped) lang.Language { return k }, func(add, _ lang.Mutant) []lang.Mutant { return []lang.Mutant{add} }},
		{"all, then selected", func(k mapped) lang.Language { return k }, func(k mapped) lang.Language { return narrowed{k} }, func(add, sub lang.Mutant) []lang.Mutant { return []lang.Mutant{add, sub} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, k, cfg, add, sub := mappedByStarted(t)
			targets := map[string]cycle.Target{".": {Funcs: []string{"add", "sub"}}}
			all := func(lang.Mutant) bool { return true }
			if _, problem := PassOneMappedBy(runwire.Broker, git.Adapter{}, targets, k, plainSelection(tc.first(k), cfg, root), cfg, root, map[string]string{}, all); problem != "" {
				t.Fatal(problem)
			}
			cfg.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}

			left, problem := PassOneMappedBy(runwire.Broker, git.Adapter{}, targets, k, plainSelection(tc.second(k), cfg, root), cfg, root, map[string]string{}, all)

			slices.SortFunc(left, func(a, b lang.Mutant) int { return cmp.Compare(a.Line, b.Line) })
			b, _ := os.ReadFile(k.log)
			if want, runs := tc.want(add, sub), strings.Fields(string(b)); problem != "" || !slices.Equal(left, want) || len(runs) != 2 {
				t.Errorf("got %v, runs %v, problem %q; want %v from a second run", left, runs, problem, want)
			}
		})
	}
}
