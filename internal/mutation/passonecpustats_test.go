package mutation

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// logPassOneStats logs the CPU limit's counts on the "pass 1 stats" line
// (#1047): how many mutants their CPU limit ended, how many measuring runs
// the helper made and their wall time.
func TestLogPassOneStatsCPU(t *testing.T) {
	po := statsReporting{stats: lang.PassOneStats{CPULimited: 2, CPUBaselines: 1, CPUBaselineMs: 340}}
	var c runner.Config
	c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

	logPassOneStats(po, nil, c, "calc", 1)

	got := metricsNamed(t, c.Metrics, "pass 1 stats")
	if len(got) != 1 || got[0]["cpuLimited"] != float64(2) || got[0]["cpuBaselines"] != float64(1) || got[0]["cpuBaselineMs"] != float64(340) {
		t.Errorf("pass 1 stats lines = %v; want one with cpuLimited 2, cpuBaselines 1, cpuBaselineMs 340", got)
	}
}
