package toy

import (
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
)

// The coverage map's run asked for no unit runs no test, but the packages
// still build: a file bash -n rejects is a build failure (#2065).
func TestUnitsOfNoneRunsNoTest(t *testing.T) {
	for _, c := range []struct {
		name, calc, stdout string
	}{
		{"it builds", toyCalc, ""},
		{"a broken file", "add() {\n\tif true\n\techo 42\n}\n", "build-failed calc.toy\n"},
	} {
		dir := t.TempDir()
		fixture.WriteFile(t, filepath.Join(dir, "calc.toy"), c.calc)
		fixture.WriteFile(t, filepath.Join(dir, "calc_test.toy"), ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n")
		argv := Toy{}.Units(time.Minute, []lang.Unit{}).Argv
		cmd := exec.Command(argv[0], argv[1:]...)
		cmd.Dir = dir

		stdout, err := cmd.Output()

		if err != nil || string(stdout) != c.stdout {
			t.Errorf("%s: stdout %q (%v), want %q", c.name, stdout, err, c.stdout)
		}
	}
}
