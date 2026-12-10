package mutation

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// Each function a detection map pass one misses writes one "store miss"
// line, the counterpart of its "store hit" line, so the hit rate is hits
// over both: the first check misses both functions, the second neither.
func TestPassOneMappedMissesAreLogged(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	calc := "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": calc, "calc_test.toy": ". ./calc.toy\ntest_add() {\n\tadd 2 3\n}\n"})
	add := removed("calc.toy", 2, "\techo $(($1 + $2))")
	sub := removed("calc.toy", 5, "\techo $(($1 - $2))")
	k := mapped{killed: map[string][]lang.Mutant{"add": nil, "sub": {sub}}, escaped: map[string][]lang.Mutant{"add": {add}}, log: filepath.Join(t.TempDir(), "runs")}
	c := runner.LoadConfig()
	c.TestTimeout, c.Cache, c.Metrics = 10*time.Second, t.TempDir(), filepath.Join(t.TempDir(), "metrics.jsonl")
	var misses []int
	for range 2 {
		c.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}

		if _, problem := PassOneMapped(map[string]cycle.Target{".": {Funcs: []string{"add", "sub"}}}, k, k, c, root, map[string]string{}, func(lang.Mutant) bool { return true }); problem != "" {
			t.Fatal(problem)
		}

		misses = append(misses, mapMisses(t, c.Metrics))
	}
	if misses[0] != 2 || misses[1] != 2 {
		t.Errorf("store misses after each check %v, want [2 2]", misses)
	}
}

// mapMisses counts the "store miss" lines of map pass one in the metrics
// file at path.
func mapMisses(t *testing.T, path string) int {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	n := 0
	for d := json.NewDecoder(f); d.More(); {
		var rec struct{ Msg, Store string }
		if err := d.Decode(&rec); err != nil {
			t.Fatal(err)
		}
		if rec.Msg == "store miss" && rec.Store == "map pass one" {
			n++
		}
	}
	return n
}
