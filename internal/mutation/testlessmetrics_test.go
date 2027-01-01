package mutation

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// The events tell a check of a package without tests (#2130) as one shard,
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
			var heard domaineventtest.Memory
			cfg.Events = &heard
			s := BoundSelection(testruntest.MapOf(testlessCov()), l, cfg, root, nil, SelectionFacts{})

			for range 2 {
				if _, problem := PassOneBy(runwire.Broker, git.Adapter{}, map[string]cycle.Target{"calc": c.target}, l, s, cfg, root, map[string]string{}, func(lang.Mutant) bool {
					return true
				}); problem != "" {
					t.Fatal(problem)
				}
			}

			planned := plannedRuns(t, &heard)
			if len(planned) != 2 {
				t.Fatalf("planned runs %+v, want two", planned)
			}
			for _, run := range planned {
				if run.Shards != 1 || run.Whole != c.whole {
					t.Errorf("planned run %+v, want 1 shard, whole %v", run, c.whole)
				}
			}
			hits := 0
			for _, hit := range eventsOf[domainevent.StoreHitOfRun](&heard) {
				if hit.Store == "report" && strings.Contains(strings.Join(hit.Argv, " "), "pass-one check fp") {
					hits++
				}
			}
			if hits != 1 {
				t.Errorf("%d store hits of the check, want one", hits)
			}
		})
	}
}
