package golang

import (
	"testing"
	"time"
)

// Times reads the preamble's stdout strictly (#1809): exactly one object
// with both times. Anything else there is a problem, never a time of 0,
// from which core would compute too short a limit.
func TestTimesOnStdout(t *testing.T) {
	timed, own, err := Go{}.Times([]byte("{\"test_ns\": 0, \"ns\": 2500000000}\n"))

	if err != nil || timed != 0 || own != 2500*time.Millisecond {
		t.Errorf("Times = %v, %v, %v; want 0s, 2.5s, no error", timed, own, err)
	}
	for _, stdout := range []string{
		"",
		"\n",
		"ran\n",
		"null\n",
		"{}\n",
		"{\"ns\": 1}\n",
		"{\"test_ns\": 1}\n",
		"{\"test_ns\": 1, \"ns\": 1, \"more\": 1}\n",
		"{\"test_ns\": 1, \"ns\": 1}\n{\"test_ns\": 1, \"ns\": 1}\n",
		"{\"test_ns\": 1, \"ns\": 1}\nran\n",
		"ran\n{\"test_ns\": 1, \"ns\": 1}\n",
	} {
		if timed, own, err := (Go{}).Times([]byte(stdout)); err == nil || timed != 0 || own != 0 {
			t.Errorf("Times of %q = %v, %v, %v; want an error and no times", stdout, timed, own, err)
		}
	}
}
