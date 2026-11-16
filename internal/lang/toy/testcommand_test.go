package toy

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// The test command runs each _test.toy file with sh: one that exits 0
// passes. Its stdout is what Parse reads.
func TestTestCommand(t *testing.T) {
	calc := "add() { echo $(($1 + $2)); }\n"
	for _, c := range []struct {
		name   string
		files  map[string]string
		result lang.Result
		cause  string
	}{
		{"passes", map[string]string{"calc.toy": calc, "calc_test.toy": ". ./calc.toy\n[ \"$(add 2 3)\" = 5 ]\n"}, lang.Green, ""},
		{"one fails", map[string]string{
			"calc.toy":      calc,
			"calc_test.toy": ". ./calc.toy\n[ \"$(add 2 3)\" = 5 ]\n",
			"more_test.toy": ". ./calc.toy\n[ \"$(add 2 3)\" = 6 ]\n",
		}, lang.Red, ""},
		{"no tests", map[string]string{"calc.toy": calc}, lang.Amber, "zero-tests"},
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

			if r, cause := (Toy{}).Parse(stdout); err != nil || r != c.result || cause != c.cause {
				t.Errorf("stdout %q (%v): %v, %q; want %v, %q", stdout, err, r, cause, c.result, c.cause)
			}
		})
	}
}
