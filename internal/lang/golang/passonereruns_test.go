package golang

import (
	"encoding/json"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// MutationFiles hands the run's rerun mode to the helper (#1427): defer
// lists a wall timeout for todd's rerun after every package; alone is that
// rerun, on one worker so nothing runs beside it.
func TestPassOneFilesReruns(t *testing.T) {
	for _, tc := range []struct {
		reruns  string
		workers int // 0: any
	}{{"defer", 0}, {"alone", 1}} {
		fm := Go{}.PassOneFor(lang.PassOneRun{Listing: []byte(`{"killed":[]}`), Reruns: tc.reruns}).(filesMutator).MutationFiles("calc", nil)
		var cfg struct {
			Reruns  string
			Workers int
		}
		if err := json.Unmarshal(fm[".todd-passone/config.json"], &cfg); err != nil {
			t.Fatalf("config.json %q: %v", fm[".todd-passone/config.json"], err)
		}
		if cfg.Reruns != tc.reruns || tc.workers != 0 && cfg.Workers != tc.workers {
			t.Errorf("config.json %s: want Reruns %q, workers %d", fm[".todd-passone/config.json"], tc.reruns, tc.workers)
		}
	}
}
