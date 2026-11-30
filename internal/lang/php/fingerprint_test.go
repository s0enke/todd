//go:build php

package php

import (
	"os"
	"os/exec"
	"testing"

	"github.com/s0enke/todd/internal/outcomes"
)

var _ outcomes.Fingerprinter = PHP{}

// The toolchain fingerprint (the outcome cache's contract, #351) is the
// same each time through the real PHP and changes with its extension set:
// without the ini scan dir, the extensions it enables are not loaded.
func TestFingerprint(t *testing.T) {
	run := func(env ...string) string {
		t.Helper()
		argv := PHP{}.Fingerprint()
		cmd := exec.Command(argv[0], argv[1:]...)
		cmd.Env = append(os.Environ(), env...)
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("%q: %v", argv, err)
		}
		return string(out)
	}

	first := run()
	if second := run(); second != first {
		t.Errorf("twice: got\n%s\nthen\n%s", first, second)
	}
	if other := run("PHP_INI_SCAN_DIR="); other == first {
		t.Errorf("another extension set: got the same fingerprint\n%s", other)
	}
}
