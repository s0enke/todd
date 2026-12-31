package mutation

import (
	"fmt"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// The metrics tell a check of a package without tests (#2130) as one shard,
// and whether it was of the whole package. The second check takes the stored
// report, and one store hit tells it.
func TestPassOneCheckOfAPackageWithoutTestsInTheMetrics(t *testing.T) {
	for name, c := range map[string]struct {
		target cycle.Target
		whole  bool
	}{
		"one function":      {target: cycle.Target{Funcs: []string{"add"}}},
		"the whole package": {target: cycle.Target{Whole: true}, whole: true},
	} {
		t.Run(name, func(t *testing.T) {
			root := checkingRoot(t)
			var runs []lang.PassOneRun
			l := checking{runs: &runs}
			cfg := checkingConfig(t, l, root)
			s := BoundSelection(testruntest.MapOf(testlessCov()), l, cfg, root, nil, SelectionFacts{})

			for range 2 {
				if _, problem := PassOneBy(runwire.Broker, git.Adapter{}, map[string]cycle.Target{"calc": c.target}, l, s, cfg, root, map[string]string{}, func(lang.Mutant) bool {
					return true
				}); problem != "" {
					t.Fatal(problem)
				}
			}

			lines := preambleRunLines(t, cfg.Metrics)
			if len(lines) != 2 {
				t.Fatalf("pass 1 runs %v, want two", lines)
			}
			for _, line := range lines {
				if line["shards"] != 1.0 || line["whole"] != c.whole {
					t.Errorf("pass 1 run %v, want 1 shard, whole %v", line, c.whole)
				}
			}
			hits := 0
			for _, hit := range metricsNamed(t, cfg.Metrics, "store hit") {
				if hit["store"] == "report" && strings.Contains(fmt.Sprint(hit["argv"]), "pass-one check fp") {
					hits++
				}
			}
			if hits != 1 {
				t.Errorf("%d store hits of the check, want one", hits)
			}
		})
	}
}
