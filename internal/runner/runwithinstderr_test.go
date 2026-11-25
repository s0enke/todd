package runner

import (
	"testing"
	"time"
)

// A command that fails after printing keeps its stdout and gives the tail
// of its stderr too (#948): a tool's reason is in its stderr.
func TestRunWithinStderrKeepsTheTail(t *testing.T) {
	out, stderr, exit, timedOut, err := Exec{}.RunWithinStderr(t.TempDir(), time.Minute, []string{"sh", "-c", "echo out; echo boom >&2; exit 1"})

	if string(out) != "out\n" || stderr != "boom" || exit != 1 || timedOut || err != nil {
		t.Errorf("stdout %q, stderr %q, exit %d, timed out %v, err %v; want out, boom, 1", out, stderr, exit, timedOut, err)
	}
}
