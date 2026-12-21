package mutation

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// statsPassOne is caughtPassOne whose reports carry pass-one stats with one
// type-check-removed mutant (#1169).
type statsPassOne struct{ caughtPassOne }

func (statsPassOne) PassOneStats([]byte) lang.PassOneStats {
	return lang.PassOneStats{Reruns: 2, TypeCheckRemoved: 1, TypeCheckRemovedMutants: []lang.PassOneRemoved{{File: "calc.toy", Line: 2, Mutator: "statement/remove", ID: "m2"}}}
}

// Each pass-one run of Caught that reads logs the helper's "pass 1 stats" and
// one "pass 1 type-check removed" line per removed mutant, as SetBy does
// (#1169); a failed run logs neither.
func TestCaughtInLogsPassOneStats(t *testing.T) {
	root := caughtInRoot(t)
	units := map[string][]lang.Unit{"m1": {{Package: ".", Test: "test_weak"}}, "m2": {{Package: ".", Test: "test_add"}}}
	mutants := []lang.Mutant{caughtInMutant("m1"), caughtInMutant("m2")}
	for _, tc := range []struct {
		script string
		lines  int
	}{
		{"printf 'k m1\\n' > report", 1},
		{"exit 3", 0},
	} {
		c := runner.LoadConfig()
		c.PassOne = true
		c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

		_, _ = Caught(toddignore.VCS, statsPassOne{newCaughtPassOne(tc.script)}, c, map[string]string{".": "."}, root, nil, mutants, func(m lang.Mutant) []lang.Unit { return units[m.ID] })

		stats, removed := metricsNamed(t, c.Metrics, "pass 1 stats"), metricsNamed(t, c.Metrics, "pass 1 type-check removed")
		if len(stats) != tc.lines || len(removed) != tc.lines {
			t.Fatalf("%s: %d stats lines, %d removed lines; want %d each", tc.script, len(stats), len(removed), tc.lines)
		}
		if tc.lines == 0 {
			continue
		}
		if s := stats[0]; s["package"] != "." || s["reruns"] != 2.0 || s["typeCheckRemoved"] != 1.0 || s["ms"] == nil {
			t.Errorf("%s: stats line %v; want package ., 2 reruns, 1 removed, ms", tc.script, s)
		}
		if r := removed[0]; r["package"] != "." || r["file"] != "calc.toy" || r["line"] != 2.0 || r["mutator"] != "statement/remove" || r["id"] != "m2" {
			t.Errorf("%s: removed line %v; want package ., calc.toy:2 statement/remove m2", tc.script, r)
		}
	}
}
