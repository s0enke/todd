package toy

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// The mutant list has a record for each mutant Mutation would run, all
// killed, and runs no test.
func TestMutantList(t *testing.T) {
	calc := "add() {\n\techo $(($1 + $2))\n}\npad() {\n\tx=$1\n\techo \"$1\"\n}\n"
	for _, c := range []struct {
		name   string
		funcs  []string
		report string
	}{
		{"all", nil, "killed calc.toy 2 \techo $(($1 + $2))\nkilled calc.toy 5 \tx=$1\nkilled calc.toy 6 \techo \"$1\"\n"},
		{"only pad", []string{"pad"}, "killed calc.toy 5 \tx=$1\nkilled calc.toy 6 \techo \"$1\"\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			for name, src := range map[string]string{
				"calc.toy":      calc,
				"calc_test.toy": "test_ran() {\n\ttouch ran\n}\n",
			} {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			argv, report := Toy{}.MutantList(".", c.funcs)
			if len(argv) == 0 {
				t.Fatal("no list command")
			}
			cmd := exec.Command(argv[0], argv[1:]...)
			cmd.Dir = dir

			out, err := cmd.CombinedOutput()

			got, rerr := os.ReadFile(filepath.Join(dir, report))
			after, _ := os.ReadFile(filepath.Join(dir, "calc.toy"))
			_, ran := os.Stat(filepath.Join(dir, "ran"))
			if err != nil || rerr != nil || string(got) != c.report || string(after) != calc || ran == nil {
				t.Errorf("run %q (%v), report %q (%v), calc.toy after %q, a test ran: %v; want report %q, calc.toy as before, no test run", out, err, got, rerr, after, ran == nil, c.report)
			}
		})
	}
}
