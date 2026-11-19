package toy

import (
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
)

// A test that ends without returning crashed: it prints a "panic <test>"
// record (#815), whether a fatal shell error, an exit or a signal ended it.
// A test that returns a failure still prints "fail <test>".
func TestRunReportsATestThatEndsWithoutReturning(t *testing.T) {
	for _, c := range []struct {
		name, body, record string
	}{
		{"unset variable", `: "${m:?no map}"`, "panic"},
		{"division by zero", "echo $((1 / 0))", "panic"},
		{"exit", "exit 0", "panic"},
		{"signal", "kill -TERM $BASHPID", "panic"},
		{"failed check", "false", "fail"},
		{"passed check", "true", "pass"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			fixture.WriteFile(t, filepath.Join(dir, "calc_test.toy"), "test_it() {\n\t"+c.body+"\n}\n")
			argv := Toy{}.TestCommand(time.Minute)
			cmd := exec.Command(argv[0], argv[1:]...)
			cmd.Dir = dir

			stdout, err := cmd.Output()

			if want := c.record + " test_it\n"; err != nil || string(stdout) != want {
				t.Errorf("stdout %q (%v), want %q", stdout, err, want)
			}
		})
	}
}
