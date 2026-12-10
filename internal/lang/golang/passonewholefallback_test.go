package golang

import (
	"reflect"
	"testing"
)

// PassOneStats reads the head of a failed one build's output (#1266), so todd
// logs why the package fell back whole.
func TestPassOneStatsWholeFallbackOutput(t *testing.T) {
	got := (Go{}).PassOneStats([]byte(`{"wholeFallback":true,"wholeFallbackOutput":["# example.com/calc","sw_calc.go:3:2: undefined: x"],"killed":[]}`))

	want := []string{"# example.com/calc", "sw_calc.go:3:2: undefined: x"}
	if !got.WholeFallback || !reflect.DeepEqual(got.WholeFallbackOutput, want) {
		t.Errorf("got wholeFallback %v, output %q; want true, %q", got.WholeFallback, got.WholeFallbackOutput, want)
	}
}
