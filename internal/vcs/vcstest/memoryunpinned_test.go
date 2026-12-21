package vcstest

import "testing"

// The in-memory adapter refuses the pattern forms that no contract row pins
// yet, and a root that leaves the repo top by its path relative to the top
// (#1686).
func TestMemoryFailsOnAnUnpinnedForm(t *testing.T) {
	for _, c := range []struct{ name, root, patterns string }{
		{"a carriage return", "/repo", "a.go\r\n"},
		{"a byte-order mark", "/repo", "\xef\xbb\xbfa.go\n"},
		{"a question mark", "/repo", "a.g?\n"},
		{"a bracket", "/repo", "[a].go\n"},
		{"a root that escapes the top", "/repo/../other", "a.go\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := &failed{TB: t}
			got := Memory{T: f, Top: "/repo", Files: []string{"a.go", "d/a.go"}}.IgnoredBy(c.root, c.patterns)
			if f.msg == "" {
				t.Errorf("IgnoredBy(%q, %q) = %v, want the test failed", c.root, c.patterns, got)
			}
		})
	}
}
