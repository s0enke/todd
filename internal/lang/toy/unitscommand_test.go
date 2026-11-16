package toy

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// The units command runs the tests of the given units; none if none.
func TestUnitsCommand(t *testing.T) {
	dir := t.TempDir()
	for name, src := range map[string]string{
		"calc.toy":      toyCalc,
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\ntest_wrong() {\n\t[ \"$(add 2 3)\" = 6 ]\n}\n",
		"more_test.toy": ". ./calc.toy\ntest_more() {\n\t[ \"$(add 1 1)\" = 2 ]\n}\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct {
		units  []lang.Unit
		stdout string
	}{
		{[]lang.Unit{{Package: ".", Test: "test_more"}, {Package: ".", Test: "test_wrong"}}, "fail test_wrong\npass test_more\n"},
		{nil, ""},
	} {
		argv := Toy{}.UnitsCommand(nil, c.units)
		if len(argv) == 0 {
			t.Fatalf("%v: no command", c.units)
		}
		cmd := exec.Command(argv[0], argv[1:]...)
		cmd.Dir = dir

		stdout, err := cmd.Output()

		if err != nil || string(stdout) != c.stdout {
			t.Errorf("%v: stdout %q (%v), want %q", c.units, stdout, err, c.stdout)
		}
	}
}
