package golang

import "testing"

// PassOneStats reads how many mutants their CPU limit ended from the helper's
// report (#1047), so todd logs it.
func TestPassOneStatsCPU(t *testing.T) {
	got := (Go{}).PassOneStats([]byte(`{"cpuLimited":2,"killed":[]}`))
	if got.CPULimited != 2 {
		t.Errorf("PassOneStats = %+v; want cpuLimited 2", got)
	}
}
