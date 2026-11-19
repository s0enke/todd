package toy

import (
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
)

// A package with a .toy file bash -n rejects prints a build-failed record
// after its package record and runs none of its tests; the other packages
// still run theirs (#769), as go test does.
func TestRunFailsTheBuildOfOnePackage(t *testing.T) {
	dir := t.TempDir()
	for name, src := range map[string]string{
		"calc.toy":         "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy":    ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
		"e2e/e2e_test.toy": ". ./calc.toy\ntest_e2e() {\n\t[ \"$(add 1 1)\" = 2 ]\n}\n",
		"geo/geo.toy":      "area() {\n",
		"geo/geo_test.toy": ". ./geo/geo.toy\ntest_area() {\n\t[ \"$(area 2 3)\" = 6 ]\n}\n",
	} {
		fixture.WriteFile(t, filepath.Join(dir, name), src)
	}
	argv := Toy{}.TestCommand(time.Minute)
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = dir

	stdout, err := cmd.Output()

	if want := "pass test_add\npackage e2e\npass test_e2e\npackage geo\nbuild-failed geo/geo.toy\n"; err != nil || string(stdout) != want {
		t.Errorf("stdout %q (%v), want %q", stdout, err, want)
	}
}
