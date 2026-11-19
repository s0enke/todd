package toy

import (
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
)

// toy_skip ends a test as passed, as Go's Parse counts a skipped test as
// run: the checks after it never run (#791).
func TestSkipPasses(t *testing.T) {
	dir := t.TempDir()
	fixture.WriteFile(t, filepath.Join(dir, "calc.toy"), toyCalc)
	fixture.WriteFile(t, filepath.Join(dir, "calc_test.toy"), ". ./calc.toy\ntest_skipped() {\n\ttoy_skip\n\t[ \"$(add 2 3)\" = 6 ]\n}\n")
	argv := Toy{}.NamedTestsCommand(time.Minute, []string{"test_skipped"})
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = dir

	stdout, err := cmd.Output()

	if want := "pass test_skipped\n"; err != nil || string(stdout) != want {
		t.Errorf("stdout %q (%v), want %q", stdout, err, want)
	}
}
