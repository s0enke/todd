package mutation

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// logPassOneStats logs on the "pass 1 stats" line how many mutants their CPU
// limit ended (#1047).
func TestLogPassOneStatsCPU(t *testing.T) {
	po := statsReporting{stats: lang.PassOneStats{CPULimited: 2}}
	var c runner.Config
	c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

	logPassOneStats(po, nil, c, "calc", 1)

	got := metricsNamed(t, c.Metrics, "pass 1 stats")
	if len(got) != 1 || got[0]["cpuLimited"] != float64(2) {
		t.Errorf("pass 1 stats lines = %v; want one with cpuLimited 2", got)
	}
}
