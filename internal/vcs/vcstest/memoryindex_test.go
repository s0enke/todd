package vcstest

import "testing"

// The in-memory adapter refuses to tell the index of a repo without a
// commit, which no contract row pins (#1818).
func TestMemoryFailsOnTheIndexWithoutACommit(t *testing.T) {
	f := &failed{TB: t}
	m, _ := State{Tracked: []string{"a.go"}, NoCommit: true}.Memory(f, "/repo")
	got, err := m.File("/repo", "", "a.go")
	if f.msg == "" {
		t.Errorf("File at the empty rev = %q, %v, want the test failed", got, err)
	}
}
