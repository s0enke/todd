package mutation

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// storedTiered is tiered with a toolchain fingerprint, which the outcome
// store needs.
type storedTiered struct{ tiered }

func (storedTiered) Fingerprint() []string { return []string{"echo", "stored tiered"} }

// A check with the killer hint takes the run a tiered check stored (#1291,
// roborev 730): the hint-free check stores the fast tier's run, and the
// slow tier's when the fast one left the mutant alive, so the next check,
// which plans the killer alone, finds them and runs nothing.
func TestRunMutantReusesStoredTiers(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	files := map[string]string{"calc.toy": "sub() {\n\techo $(($1 - $2))\n}\n"}
	root := fixture.Committed(t, files)
	m := lang.Mutant{File: "calc.toy", Line: 2, Mutator: "statement/remove", Diff: "@@ -2 +2 @@\n-\techo $(($1 - $2))\n+:\n"}
	for _, c := range []struct {
		name     string
		units    []lang.Unit
		killer   lang.UnitID
		runs     []string
		survived bool
	}{
		{"the fast tier detected it", []lang.Unit{{Package: "slow", Test: "test_slow", Elapsed: 40 * time.Second}, {Package: "fast", Test: "test_fast", Elapsed: time.Second}, {Package: "fast", Test: "fail_fast", Elapsed: time.Second}},
			lang.UnitID{"fast", "fail_fast"}, []string{"units+test_fast+fail_fast"}, false},
		{"the slow tier detected it", []lang.Unit{{Package: "slow", Test: "fail_slow", Elapsed: 40 * time.Second}, {Package: "slow", Test: "test_slow", Elapsed: time.Second}, {Package: "fast", Test: "test_fast", Elapsed: time.Second}},
			lang.UnitID{"slow", "fail_slow"}, []string{"units+test_fast", "units+fail_slow+test_slow"}, false},
		{"it survived both tiers", []lang.Unit{{Package: "slow", Test: "test_slow", Elapsed: 40 * time.Second}, {Package: "fast", Test: "test_a", Elapsed: time.Second}, {Package: "fast", Test: "test_b", Elapsed: time.Second}},
			lang.UnitID{"fast", "test_b"}, []string{"units+test_a+test_b", "units+test_slow"}, true},
		{"it survived one fast tier", []lang.Unit{{Package: "fast", Test: "test_a", Elapsed: time.Second}, {Package: "fast", Test: "test_b", Elapsed: time.Second}},
			lang.UnitID{"fast", "test_b"}, []string{"units+test_a+test_b"}, true},
		{"it survived one slow tier", []lang.Unit{{Package: "slow", Test: "test_a", Elapsed: 40 * time.Second}, {Package: "slow", Test: "test_b", Elapsed: time.Second}},
			lang.UnitID{"slow", "test_b"}, []string{"units+test_a+test_b"}, true},
	} {
		k := storedTiered{tiered{log: filepath.Join(t.TempDir(), "runs.log")}}
		cfg := runner.LoadConfig()
		cfg.TestTimeout, cfg.Cache, cfg.Metrics = 60*time.Second, t.TempDir(), filepath.Join(t.TempDir(), "metrics.jsonl")
		cfg.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}
		full := covcache.PlanAgainst(c.units, lang.UnitID{})
		runMutant(toddignore.VCS, k, cfg, root, files, m, full, full)

		survived, _, problem := runMutant(toddignore.VCS, k, cfg, root, files, m, covcache.PlanAgainst(c.units, c.killer), full)

		if got := runLines(t, k.log); survived != c.survived || problem != "" || !slices.Equal(got, c.runs) {
			t.Errorf("%s: survived %v, problem %q, runs %v; want %v from the store, runs %v", c.name, survived, problem, got, c.survived, c.runs)
		}
	}
}
