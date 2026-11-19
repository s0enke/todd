package toy

import (
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
)

// An empty selection runs no test but still builds the packages, as Go's
// empty -run pattern over ./... does: a .toy file bash -n rejects is a
// build failure even when no test is named (#791).
func TestEmptySelectionBuildsPackages(t *testing.T) {
	for _, c := range []struct {
		name, calc, stdout string
	}{
		{"broken untested file", "add() {\n\tif true\n\techo 42\n}\n", "build-failed calc.toy\n"},
		{"failing test", toyCalc, ""},
	} {
		dir := t.TempDir()
		fixture.WriteFile(t, filepath.Join(dir, "calc.toy"), c.calc)
		fixture.WriteFile(t, filepath.Join(dir, "calc_test.toy"), ". ./calc.toy\ntest_wrong() {\n\t[ \"$(add 2 3)\" = 6 ]\n}\n")
		argv := Toy{}.NamedTestsCommand(time.Minute, nil)
		cmd := exec.Command(argv[0], argv[1:]...)
		cmd.Dir = dir

		stdout, err := cmd.Output()

		if err != nil || string(stdout) != c.stdout {
			t.Errorf("%s: stdout %q (%v), want %q", c.name, stdout, err, c.stdout)
		}
	}
}
