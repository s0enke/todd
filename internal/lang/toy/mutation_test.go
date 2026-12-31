package toy

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// The mutation run removes each body line of the given functions (all if
// none) in turn, replacing it with ":", runs the tests, and reports the
// mutant killed when a test fails, else survived, with the line it
// removed, as it was. The file is restored.
func TestMutation(t *testing.T) {
	calc := "add() {\n\techo $(($1 + $2))\n}\npad() {\n\tx=$1\n\techo \"$1\"\n}\n"
	for _, c := range []struct {
		name   string
		funcs  []string
		report string
	}{
		{"all", nil, "killed calc.toy 2 \techo $(($1 + $2))\ncaught calc.toy 2 test_add\nsurvived calc.toy 5 \tx=$1\nkilled calc.toy 6 \techo \"$1\"\ncaught calc.toy 6 test_pad\n"},
		{"only pad", []string{"pad"}, "survived calc.toy 5 \tx=$1\nkilled calc.toy 6 \techo \"$1\"\ncaught calc.toy 6 test_pad\n"},
		{"only add", []string{"add"}, "killed calc.toy 2 \techo $(($1 + $2))\ncaught calc.toy 2 test_add\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			for name, src := range map[string]string{
				"calc.toy":      calc,
				"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\ntest_pad() {\n\t[ \"$(pad x)\" = x ]\n}\n",
			} {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			argv, report := Toy{}.Mutation(".", c.funcs)
			if len(argv) == 0 {
				t.Fatal("no mutation command")
			}
			cmd := exec.Command(argv[0], argv[1:]...)
			cmd.Dir = dir

			out, err := cmd.CombinedOutput()

			got, rerr := os.ReadFile(filepath.Join(dir, report))
			after, _ := os.ReadFile(filepath.Join(dir, "calc.toy"))
			if err != nil || rerr != nil || withoutReads(got) != c.report || string(after) != calc {
				t.Errorf("run %q (%v), report %q (%v), calc.toy after %q; want report %q, calc.toy as before", out, err, got, rerr, after, c.report)
			}
		})
	}
}
