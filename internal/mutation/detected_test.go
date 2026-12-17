package mutation

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A mutant is detected when a run with it in place is not green (GLOSSARY.md:
// the tests fail or time out), unless no test ran in it (#707).
func TestDetected(t *testing.T) {
	for _, c := range []struct {
		r     lang.Result
		cause string
		want  bool
	}{
		{lang.Green, "", false},
		{lang.Red, "", true},
		{lang.Amber, "timeout", true},
		{lang.Amber, "panic", true},
		{lang.Amber, "zero-tests", false},
	} {
		if got := Detected(c.r, c.cause); got != c.want {
			t.Errorf("Detected(%v, %q) = %v, want %v", c.r, c.cause, got, c.want)
		}
	}
}
