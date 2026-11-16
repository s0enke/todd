package toy

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// toyCalc is a toy production file: add adds.
const toyCalc = "add() {\n\techo $(($1 + $2))\n}\n"

// The test command runs each test_ function of each _test.toy file, the
// file sourced first, and prints one record per test. A test passes when
// its function returns 0.
func TestTestCommand(t *testing.T) {
	for _, c := range []struct {
		name   string
		files  map[string]string
		stdout string
		result lang.Result
		cause  string
	}{
		{"passes", map[string]string{
			"calc.toy":      toyCalc,
			"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
		}, "pass test_add\n", lang.Green, ""},
		{"one fails", map[string]string{
			"calc.toy":      toyCalc,
			"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\ntest_wrong() {\n\t[ \"$(add 2 3)\" = 6 ]\n}\n",
			"more_test.toy": ". ./calc.toy\ntest_more() {\n\t[ \"$(add 1 1)\" = 2 ]\n}\n",
		}, "pass test_add\nfail test_wrong\npass test_more\n", lang.Red, ""},
		{"no tests", map[string]string{"calc.toy": toyCalc}, "", lang.Amber, "zero-tests"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			for name, src := range c.files {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			argv := Toy{}.TestCommand(time.Minute)
			cmd := exec.Command(argv[0], argv[1:]...)
			cmd.Dir = dir

			stdout, err := cmd.Output()

			if r, cause := (Toy{}).Parse(stdout); err != nil || string(stdout) != c.stdout || r != c.result || cause != c.cause {
				t.Errorf("stdout %q (%v): %v, %q; want %q: %v, %q", stdout, err, r, cause, c.stdout, c.result, c.cause)
			}
		})
	}
}
