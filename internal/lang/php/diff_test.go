package php

import "testing"

// diff is the lines between a and b's common head and tail, numbered from
// the first line after the head, even where the two overlap.
func TestDiff(t *testing.T) {
	for _, c := range []struct{ name, a, b, want string }{
		{"a changed line", "a\nb\nc\n", "a\nX\nc\n", "@@ -2 +2 @@\n-b\n+X\n"},
		{"the first line", "a\nb\n", "X\nb\n", "@@ -1 +1 @@\n-a\n+X\n"},
		{"a line added after its twin", "a\n", "a\na\n", "@@ -2 +2 @@\n+a\n"},
		{"a line removed after its twin", "a\na\n", "a\n", "@@ -2 +2 @@\n-a\n"},
		{"equal", "a\n", "a\n", "@@ -3 +3 @@\n"},
	} {
		if got := diff(c.a, c.b); got != c.want {
			t.Errorf("%s: diff = %q, want %q", c.name, got, c.want)
		}
	}
}
