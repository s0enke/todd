package main

import "testing"

// runnerFor wires the CPU baseline only when todd's config turns the CPU
// limit on (#1047); off, pass one keeps its wall limit alone.
func TestRunnerForCPULimit(t *testing.T) {
	if runnerFor(t.TempDir(), config{CPULimit: true}).cpuBaseline == nil {
		t.Error("CPULimit on: no cpuBaseline, want one")
	}
	if runnerFor(t.TempDir(), config{}).cpuBaseline != nil {
		t.Error("CPULimit off: a cpuBaseline, want none")
	}
}
