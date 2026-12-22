package vcstest

import "testing"

// With no repo, the in-memory adapter reads every line of the patterns: an
// unpinned form after a pinned one still fails the test (#1686, #1668).
func TestMemoryWithNoRepoReadsEveryLine(t *testing.T) {
	f := &failed{TB: t}

	got := Memory{T: f, Top: "/repo", Paths: []string{"a.go"}, NoRepo: true}.IgnoredBy("/repo", "a.go\na.g?\n")

	if f.msg == "" {
		t.Errorf("IgnoredBy = %v, want the test failed", got)
	}
}
