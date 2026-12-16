package toy

import (
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
)

// A "#toy:build ignore" test file is not built at all (#1410), as Go reads
// only the header of a file a build constraint excludes: a syntax error in
// its body fails no build.
func TestRunDoesNotBuildABuildIgnoredTestFile(t *testing.T) {
	dir := t.TempDir()
	for name, src := range map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
		"e2e_test.toy":  "#toy:build ignore\ntest_x() {\n",
	} {
		fixture.WriteFile(t, filepath.Join(dir, name), src)
	}
	argv := Toy{}.TestCommand(time.Minute)
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = dir

	stdout, err := cmd.Output()

	if want := "pass test_add\n"; err != nil || string(stdout) != want {
		t.Errorf("stdout %q (%v), want %q", stdout, err, want)
	}
}
