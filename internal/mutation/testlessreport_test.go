package mutation

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/lang"
)

// reportsAsked tells of each question for a stored report that heard holds:
// whether the store had it, and the last word of its key.
func reportsAsked(heard *domaineventtest.Memory) (asked []string) {
	for _, e := range heard.Events() {
		switch e := e.(type) {
		case domainevent.StoreHitOfRun:
			asked = append(asked, "hit "+e.Argv[len(e.Argv)-1])
		case domainevent.StoreMissOfRun:
			asked = append(asked, "miss "+e.Argv[len(e.Argv)-1])
		}
	}
	return asked
}

// Two checks of a package without tests (#2130) in one tree: each asks once
// for the stored report (#1596). Only a report that reads is stored.
func TestPassOneCheckOfAPackageWithoutTestsAsksOnceForItsReport(t *testing.T) {
	for name, c := range map[string]struct {
		check string // the script of the helper
		runs  int    // of the helper
		asked []string
	}{
		"a report that reads":         {"", 1, []string{"miss pass-one check fp", "hit pass-one check fp"}},
		"a report that does not read": {"printf bad > report", 2, []string{"miss pass-one check fp", "miss pass-one check fp"}},
	} {
		t.Run(name, func(t *testing.T) {
			root := checkingRoot(t)
			var runs []lang.PassOneRun
			l := checking{runs: &runs, check: c.check}
			cfg := checkingConfig(t, l, root)
			var heard domaineventtest.Memory
			cfg.Events = &heard

			for range 2 {
				if _, problem := checkingPassOne(formPassOneBy, l, cfg, root); (problem == "") != (c.check == "") {
					t.Errorf("problem %q", problem)
				}
			}

			if len(runs) != c.runs {
				t.Errorf("%d runs of the helper, want %d", len(runs), c.runs)
			}
			if got := reportsAsked(&heard); !slices.Equal(got, c.asked) {
				t.Errorf("asked %q, want %q", got, c.asked)
			}
		})
	}
}
