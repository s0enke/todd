package main

import "testing"

// runnerFor takes the rerun mode from todd's config (#1427).
func TestRunnerForReruns(t *testing.T) {
	if got := runnerFor(t.TempDir(), config{Reruns: "defer"}).reruns; got != "defer" {
		t.Errorf("reruns %q, want defer", got)
	}
}
