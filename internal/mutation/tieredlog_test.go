package mutation

import (
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// Pass two logs how it split a mutant's units into tiers (#1291): the
// count of fast and slow units and whether the slow ones ran, so the
// metrics show what the tiers saved.
func TestRunMutantLogsTiers(t *testing.T) {
	files := map[string]string{"calc.toy": "sub() {\n\techo $(($1 - $2))\n}\n"}
	root := fixture.Committed(t, files)
	m := lang.Mutant{ID: "m1", File: "calc.toy", Line: 2, Mutator: "statement/remove", Diff: "@@ -2 +2 @@\n-\techo $(($1 - $2))\n+:\n"}
	for _, c := range []struct {
		name  string
		units []lang.Unit
		want  []map[string]any
	}{
		{"the fast unit detects it", []lang.Unit{{Package: "slow", Test: "test_slow", Elapsed: 40 * time.Second}, {Package: "fast", Test: "fail_fast", Elapsed: time.Second}},
			[]map[string]any{{"file": "calc.toy", "line": 2.0, "id": "m1", "fast": 1.0, "slow": 1.0, "slow ran": false}}},
		{"it survives the fast units", []lang.Unit{{Package: "slow", Test: "test_slow", Elapsed: 40 * time.Second}, {Package: "a", Test: "test_a", Elapsed: time.Second}, {Package: "b", Test: "test_b", Elapsed: time.Second}},
			[]map[string]any{{"file": "calc.toy", "line": 2.0, "id": "m1", "fast": 2.0, "slow": 1.0, "slow ran": true}}},
		{"one tier: no line", []lang.Unit{{Package: "a", Test: "test_a", Elapsed: time.Second}}, nil},
	} {
		k := tiered{log: filepath.Join(t.TempDir(), "runs.log")}
		cfg := runner.ConfigFrom(nil)
		cfg.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")
		p := covcache.PlanAgainst(c.units, lang.UnitID{})

		runMutant(toddignore.VCS, k, cfg, root, files, m, p, p)

		var got []map[string]any
		for _, l := range metricsNamed(t, cfg.Metrics, "pass 2 tiers") {
			delete(l, "time")
			delete(l, "level")
			delete(l, "msg")
			got = append(got, l)
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: pass 2 tiers lines %v, want %v", c.name, got, c.want)
		}
	}
}
