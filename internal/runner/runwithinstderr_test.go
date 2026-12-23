package runner

import (
	"testing"
	"time"
)

// A command that fails after printing keeps its stdout and gives the tail
// of its stderr too (#948): a tool's reason is in its stderr.
func TestRunWithinStderrKeepsTheTail(t *testing.T) {
	ran, err := Exec{}.RunLimited(t.TempDir(), time.Minute, []string{"sh", "-c", "echo out; printf 'a\\nb\\nc\\nd\\n' >&2; exit 1"})

	if string(ran.Stdout) != "out\n" || ran.Stderr != "b | c | d" || ran.Exit != 1 || ran.TimedOut || err != nil {
		t.Errorf("stdout %q, stderr %q, exit %d, timed out %v, err %v; want out, b | c | d, 1", ran.Stdout, ran.Stderr, ran.Exit, ran.TimedOut, err)
	}
}
