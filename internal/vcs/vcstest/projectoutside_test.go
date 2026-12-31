package vcstest

import "testing"

// A root outside the repo has no project: the folder beside Top, the one
// above it, and one that a relative Top cannot reach (#2079).
func TestMemoryNamesNoProjectOutsideItsRepo(t *testing.T) {
	for _, r := range []struct{ top, root string }{
		{"/repo", "/other"},
		{"/repo", "/"},
		{"repo", "/repo"},
	} {
		if got := (Memory{Top: r.top, RootIDs: []string{"one"}}).Project(r.root); got != "" {
			t.Errorf("Project(%q) with the top %q: %q, want none", r.root, r.top, got)
		}
	}
}
