package vcstest

import "testing"

// With no repo, the in-memory adapter still refuses a pattern form that no
// contract row pins (#1686).
func TestMemoryWithNoRepoFailsOnAnUnpinnedForm(t *testing.T) {
	f := &failed{TB: t}

	got := Memory{T: f, Top: "/repo", Paths: []string{"a.go"}, NoRepo: true}.IgnoredBy("/repo", "a.go\r\n")

	if f.msg == "" {
		t.Errorf("IgnoredBy = %v, want the test failed", got)
	}
}
