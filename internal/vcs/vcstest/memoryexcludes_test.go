package vcstest

import "testing"

// Excludes of the in-memory adapter answers only for the pattern forms a
// contract row pins against git; any other form fails the test that asked
// (#1670, roborev 4009).
func TestMemoryExcludesFailsOnAFormNoRowPins(t *testing.T) {
	for _, c := range []struct{ name, patterns string }{
		{"a glob", "*.go\n"},
		{"a negation", "!a.go\n"},
		{"a comment", "#a.go\n"},
		{"an anchored path", "/a.go\n"},
		{"a dotfile", ".gitignore\n"},
		{"after a form that a row pins", "a.go\n*.go\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := &failed{TB: t}
			got := Memory{T: f, Top: "/repo"}.Excludes(c.patterns, "a.go")
			if f.msg == "" {
				t.Errorf("Excludes(%q) = %v, want the test failed", c.patterns, got)
			}
		})
	}
}
