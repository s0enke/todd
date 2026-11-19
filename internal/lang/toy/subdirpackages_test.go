package toy

import (
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
)

// A project's packages are its dirs (#769): the test command runs the
// root's tests, then each subdir's after a "package <dir>" record, also for
// a dir with production files only. Tests run from the root, so a test in
// e2e sources ./calc.toy.
func TestRunListsASubdirsTestsAfterItsPackage(t *testing.T) {
	dir := t.TempDir()
	for name, src := range map[string]string{
		"calc.toy":         "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy":    ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
		"e2e/e2e_test.toy": ". ./calc.toy\ntest_e2e() {\n\t[ \"$(add 1 1)\" = 2 ]\n}\n",
		"geo/geo.toy":      "area() {\n\techo $(($1 * $2))\n}\n",
	} {
		fixture.WriteFile(t, filepath.Join(dir, name), src)
	}
	argv := Toy{}.TestCommand(time.Minute)
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = dir

	stdout, err := cmd.Output()

	if want := "pass test_add\npackage e2e\npass test_e2e\npackage geo\n"; err != nil || string(stdout) != want {
		t.Errorf("stdout %q (%v), want %q", stdout, err, want)
	}
}
