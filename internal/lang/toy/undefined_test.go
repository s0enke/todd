package toy

import (
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
)

// A test that calls a function no toy file defines fails its package's
// build (#814), as Go reports an undefined name: a "build-failed <file>"
// record in place of the package's test records. The other packages still
// run.
func TestRunFailsTheBuildOnAnUndefinedCall(t *testing.T) {
	dir := t.TempDir()
	for name, src := range map[string]string{
		"calc.toy":         "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy":    ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\ntest_double() {\n\t[ \"$(double 3)\" = 6 ]\n}\n",
		"geo/geo.toy":      "area() {\n\techo $(($1 * $2))\n}\n",
		"geo/geo_test.toy": ". ./geo/geo.toy\ntest_area() {\n\t[ \"$(area 2 3)\" = 6 ]\n}\n",
	} {
		fixture.WriteFile(t, filepath.Join(dir, name), src)
	}
	argv := Toy{}.TestCommand(time.Minute)
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = dir

	stdout, err := cmd.Output()

	if want := "build-failed calc_test.toy\npackage geo\npass test_area\n"; err != nil || string(stdout) != want {
		t.Errorf("stdout %q (%v), want %q", stdout, err, want)
	}
}
