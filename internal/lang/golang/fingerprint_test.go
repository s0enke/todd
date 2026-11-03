package golang

import (
	"os"
	"os/exec"
	"testing"

	"github.com/s0enke/todd/internal/outcomes"
)

var _ outcomes.Fingerprinter = Go{}

// The toolchain fingerprint (the outcome cache's contract, #348) is the
// same each time through the real toolchain and changes with a Go setting.
func TestFingerprint(t *testing.T) {
	run := func(env ...string) string {
		t.Helper()
		argv := Go{}.Fingerprint()
		cmd := exec.Command(argv[0], argv[1:]...)
		cmd.Env = append(os.Environ(), env...)
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("%q: %v", argv, err)
		}
		return string(out)
	}

	first := run("GOFLAGS=")
	if second := run("GOFLAGS="); second != first {
		t.Errorf("twice: got\n%s\nthen\n%s", first, second)
	}
	if other := run("GOFLAGS=-tags=other"); other == first {
		t.Errorf("another GOFLAGS: got the same fingerprint\n%s", other)
	}
}
