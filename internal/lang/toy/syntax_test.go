package toy

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// A toy file sh -n rejects is toy's build failure: the test command prints
// a "build-failed <file>" record and runs no test, so the run is amber
// compile-error, as Go's.
func TestTestCommandSyntaxError(t *testing.T) {
	test := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	for _, c := range []struct {
		name   string
		files  map[string]string
		stdout string
	}{
		{"in a test file", map[string]string{"calc.toy": toyCalc, "calc_test.toy": ". ./calc.toy\ntest_add() {\n\tif [ \"$(add 2 3)\" = 5 ]\n}\n"}, "build-failed calc_test.toy\n"},
		{"in a production file", map[string]string{"calc.toy": "add() {\n\tif true\n}\n", "calc_test.toy": test}, "build-failed calc.toy\n"},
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

			stdout, _ := cmd.Output()

			if r, cause := (Toy{}).Parse(stdout); string(stdout) != c.stdout || r != lang.Amber || cause != "compile-error" {
				t.Errorf("stdout %q: %v, %q; want %q: amber, compile-error", stdout, r, cause, c.stdout)
			}
		})
	}
}
