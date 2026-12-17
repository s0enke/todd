package golang

import "testing"

// PassOneStats reads the CPU limit's counts from the helper's report
// (#1047), so todd logs them.
func TestPassOneStatsCPU(t *testing.T) {
	got := (Go{}).PassOneStats([]byte(`{"cpuLimited":2,"cpuBaselines":1,"cpuBaselineMs":340,"killed":[]}`))
	if got.CPULimited != 2 || got.CPUBaselines != 1 || got.CPUBaselineMs != 340 {
		t.Errorf("PassOneStats = %+v; want cpuLimited 2, cpuBaselines 1, cpuBaselineMs 340", got)
	}
}
