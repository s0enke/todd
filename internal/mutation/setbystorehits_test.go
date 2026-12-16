package mutation

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// TestStoreHitsAreLogged's report and pass one cases through SetBy and
// PassOneMappedBy (#1362): each store hit writes one "store hit" line
// (#698), the second check of a store path hits what the first stored.
func TestStoreHitsAreLoggedBy(t *testing.T) {
	calc := "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	add := removed("calc.toy", 2, "\techo $(($1 + $2))")
	sub := removed("calc.toy", 5, "\techo $(($1 - $2))")
	report := func(t *testing.T, c runner.Config, root, log string) {
		k := mapped{killed: map[string][]lang.Mutant{"add": nil}, escaped: map[string][]lang.Mutant{"add": {add}}, log: log}
		c.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}
		if _, problem := SetBy(k, plainSelection(k, c, root), c, k.ParseSurvivors, root, ".", map[string]string{}, []string{"add"}); problem != "" {
			t.Fatal(problem)
		}
	}
	passOne := func(t *testing.T, c runner.Config, root, log string) {
		k := mapped{killed: map[string][]lang.Mutant{"add": nil, "sub": {sub}}, escaped: map[string][]lang.Mutant{"add": {add}}, log: log}
		c.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}
		if _, problem := PassOneMappedBy(map[string]cycle.Target{".": {Funcs: []string{"add", "sub"}}}, k, plainSelection(k, c, root), c, root, map[string]string{}, func(lang.Mutant) bool { return true }); problem != "" {
			t.Fatal(problem)
		}
	}
	for _, tc := range []struct {
		name string
		run  func(t *testing.T, c runner.Config, root, log string)
		want []string // the second check's stores hit
	}{
		{"mutation report", report, []string{"report"}},
		{"detection map, pass one", passOne, []string{"map pass one", "map pass one"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{"calc.toy": calc, "calc_test.toy": ". ./calc.toy\ntest_add() {\n\tadd 2 3\n}\n"})
			log := filepath.Join(t.TempDir(), "runs.log")
			c := runner.LoadConfig()
			c.TestTimeout, c.Cache, c.Metrics = 10*time.Second, t.TempDir(), filepath.Join(t.TempDir(), "metrics.jsonl")
			tc.run(t, c, root, log)
			first := storeHits(t, c.Metrics)

			tc.run(t, c, root, log)

			if got := storeHits(t, c.Metrics)[len(first):]; len(first) != 0 || !slices.Equal(got, tc.want) {
				t.Errorf("first check hit %v, second %v; want none, then %v", first, got, tc.want)
			}
		})
	}
}
