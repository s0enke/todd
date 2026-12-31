package vcstest

import "testing"

// The in-memory adapter names a project by its RootIDs, in any order, and
// root's folder below Top, as the Git adapter does; none without a commit or
// a repo (#2079).
func TestMemoryNamesAProject(t *testing.T) {
	for _, r := range []struct {
		name string
		m    Memory
		root string
		want string
	}{
		{"the top", Memory{Top: "/repo", RootIDs: []string{"one"}}, "/repo", "one:"},
		{"below the top", Memory{Top: "/repo", RootIDs: []string{"one"}}, "/repo/a/b", "one:a/b/"},
		{"two root commits", Memory{Top: "/repo", RootIDs: []string{"two", "one"}}, "/repo", "one two:"},
		{"no commit", Memory{Top: "/repo"}, "/repo", ""},
		{"no repo", Memory{Top: "/repo", RootIDs: []string{"one"}, NoRepo: true}, "/repo", ""},
	} {
		if got := r.m.Project(r.root); got != r.want {
			t.Errorf("%s: %q, want %q", r.name, got, r.want)
		}
	}
}

// Naming the project leaves the order of the RootIDs as the test wrote it.
func TestMemoryProjectLeavesTheRootIDs(t *testing.T) {
	ids := []string{"two", "one"}
	Memory{Top: "/repo", RootIDs: ids}.Project("/repo")
	if ids[0] != "two" {
		t.Errorf("the RootIDs are now %q", ids)
	}
}
