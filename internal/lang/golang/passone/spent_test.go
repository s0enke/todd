package main

import (
	"testing"
	"time"
)

// spent: a run's CPU time spent its budget when it is within a second of it
// (#1047). The kernel ends the run at the limit, but the CPU time the process
// state reads can fall a little short of it; a second below the budget
// still counts, more than a second below does not.
func TestSpent(t *testing.T) {
	if !spent(2*time.Second, 3*time.Second) {
		t.Error("spent(2s, 3s) = false, want true: a second below the budget counts")
	}
	if spent(2*time.Second-time.Nanosecond, 3*time.Second) {
		t.Error("spent(2s-1ns, 3s) = true, want false: more than a second below the budget")
	}
}
