package golang

import "testing"

// PassOneStats reads how many vet views the helper vetted and their vet
// time (#1276), so todd logs both on the pass 1 stats line.
func TestPassOneStatsVet(t *testing.T) {
	got := (Go{}).PassOneStats([]byte(`{"vetViews":2,"vetMs":30,"killed":[]}`))
	if got.VetViews != 2 || got.VetMs != 30 {
		t.Errorf("got %d views, %d ms; want 2 views, 30 ms", got.VetViews, got.VetMs)
	}
}
