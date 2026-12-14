package main

import (
	"testing"
	"time"
)

// timedVet adds each vet run's wall time to ms (#1276), so the pass 1 stats
// line gives the time of all the views' vet runs together.
func TestTimedVet(t *testing.T) {
	var ms int64
	vet := timedVet(func(overlay string) map[string][]int {
		time.Sleep(20 * time.Millisecond)
		return map[string][]int{overlay: {3}}
	}, &ms)

	vet("a")
	got := vet("b")

	if ms < 40 || len(got["b"]) != 1 {
		t.Errorf("got %d ms, findings %v; want at least 40 ms for two 20 ms runs and vet's findings", ms, got)
	}
}
