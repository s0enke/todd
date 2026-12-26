package golang

import (
	"os/exec"
	"testing"
)

// Only the times are on the preamble's stdout (#1809): what the tests print,
// in the timed run and in the self-check, is not. Tests that fail print no
// times, and the exit code says so.
func TestPreambleStdoutHoldsOnlyTheTimes(t *testing.T) {
	root, _ := wrapperGo(t)
	timed, _ := Go{}.Mutation("calc", nil)
	argv, _ := Go{}.Preamble(timed)
	run := func(tests string) ([]byte, error) {
		t.Setenv("FAKE_TESTS", tests)
		cmd := exec.Command(argv[0], argv[1:]...)
		cmd.Dir = root
		return cmd.Output()
	}

	out, err := run("echo noise")

	if _, _, bad := (Go{}).Times(out); err != nil || bad != nil {
		t.Errorf("stdout %q, %v, %v; want only the times", out, err, bad)
	}
	if out, err := run("echo noise; exit 1"); err == nil || len(out) != 0 {
		t.Errorf("failing tests: stdout %q, %v; want none and a failed run", out, err)
	}
}
