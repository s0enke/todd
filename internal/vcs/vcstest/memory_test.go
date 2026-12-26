package vcstest

import (
	"fmt"
	"testing"
)

// failed records a Fatalf instead of ending the test.
type failed struct {
	testing.TB
	msg string
}

func (f *failed) Helper() {}

func (f *failed) Fatalf(format string, args ...any) { f.msg = fmt.Sprintf(format, args...) }

// The in-memory adapter answers only for the pattern forms a contract row
// pins against git; any other form, and a root with no path from the repo's
// top, fails the test that asked (#1666).
func TestMemoryFailsOnAFormNoRowPins(t *testing.T) {
	for _, c := range []struct{ name, root, patterns string }{
		{"a glob", "/repo", "*.go\n"},
		{"a negation", "/repo", "!a.go\n"},
		{"a comment", "/repo", "#a.go\n"},
		{"an escape", "/repo", "\\a.go\n"},
		{"a trailing space", "/repo", "a.go \n"},
		{"a dir pattern", "/repo", "d/\n"},
		{"an anchored path", "/repo", "/a.go\n"},
		{"a dot path", "/repo", "./a.go\n"},
		{"a doubled slash", "/repo", "d//a.go\n"},
		{"a dotfile", "/repo", ".gitignore\n"},
		{"a name that is a dir", "/repo", "d\n"},
		{"a path that is a dir", "/repo", "sub/d\n"},
		{"a relative root", "other", "a.go\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := &failed{TB: t}
			got := Memory{T: f, Top: "/repo", Paths: []string{"a.go", "d/a.go", "sub/d/c.go"}}.IgnoredBy(c.root, c.patterns)
			if f.msg == "" {
				t.Errorf("IgnoredBy(%q, %q) = %v, want the test failed", c.root, c.patterns, got)
			}
		})
	}
}
