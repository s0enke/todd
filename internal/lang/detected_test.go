package lang

import "testing"

// A mutant is detected when a run with it in place is not green (CONTEXT.md:
// the tests fail or time out), unless no test ran in it (#707).
func TestDetected(t *testing.T) {
	for _, c := range []struct {
		r     Result
		cause string
		want  bool
	}{
		{Green, "", false},
		{Red, "", true},
		{Amber, "timeout", true},
		{Amber, "panic", true},
		{Amber, "zero-tests", false},
	} {
		if got := Detected(c.r, c.cause); got != c.want {
			t.Errorf("Detected(%v, %q) = %v, want %v", c.r, c.cause, got, c.want)
		}
	}
}
