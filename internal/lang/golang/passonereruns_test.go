package golang

import (
	"encoding/json"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// The config hands the run's rerun mode to the helper (#1427): defer
// lists a wall timeout for todd's rerun after every package; alone is that
// rerun, on one worker so nothing runs beside it.
func TestPassOneFilesReruns(t *testing.T) {
	for _, tc := range []struct {
		reruns  string
		workers int // 0: any
	}{{"defer", 0}, {"alone", 1}} {
		in := passOneStdin(t, lang.PassOneRun{Listing: []byte(`{"killed":[]}`), Reruns: tc.reruns}, "calc")
		var cfg struct {
			Reruns  string
			Workers int
		}
		if err := json.Unmarshal(in["config"], &cfg); err != nil {
			t.Fatalf("config %q: %v", in["config"], err)
		}
		if cfg.Reruns != tc.reruns || tc.workers != 0 && cfg.Workers != tc.workers {
			t.Errorf("config %s: want Reruns %q, workers %d", in["config"], tc.reruns, tc.workers)
		}
	}
}
