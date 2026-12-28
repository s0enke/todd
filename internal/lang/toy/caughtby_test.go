package toy

import (
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
)

var _ lang.CatchNamer = Toy{}

// The report names the test that caught a mutant (#2133): the first that
// failed, also with a panic after it. A panic before any failure leaves the
// mutant without a name, as do a survivor and a listing, which runs no test.
func TestCaughtBy(t *testing.T) {
	const (
		passes = "test_passes() {\n\t:\n}\n"
		fails  = "test_fails() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
		also   = "test_also() {\n\t[ \"$(add 1 1)\" = 2 ]\n}\n"
		panics = "test_panics() {\n\t[ \"$(add 2 3)\" = 5 ] || exit 1\n}\n"
	)
	all := func() ([]string, string) { return Toy{}.Mutation(".", nil) }
	for _, c := range []struct {
		name    string
		tests   string
		command func() ([]string, string)
		want    map[string]string
	}{
		{"a test fails", passes + fails, all, map[string]string{"calc.toy:2": "test_fails"}},
		{"two tests fail", also + fails, all, map[string]string{"calc.toy:2": "test_also"}},
		{"a test fails, a later one panics", fails + panics, all, map[string]string{"calc.toy:2": "test_fails"}},
		{"a test panics, a later one fails", panics + fails, all, nil},
		{"no test catches it", passes, all, nil},
		{"a listing", fails, func() ([]string, string) { return Toy{}.MutantList(".", nil) }, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			fixture.WriteFile(t, filepath.Join(dir, "calc.toy"), "add() {\n\techo $(($1 + $2))\n}\n")
			fixture.WriteFile(t, filepath.Join(dir, "calc_test.toy"), ". ./calc.toy\n"+c.tests)
			argv, report := c.command()
			cmd := exec.Command(argv[0], argv[1:]...)
			cmd.Dir = dir

			out, err := cmd.CombinedOutput()

			b, rerr := os.ReadFile(filepath.Join(dir, report))
			if got := (Toy{}).CaughtBy(b); err != nil || rerr != nil || !maps.Equal(got, c.want) {
				t.Errorf("run %q (%v), report %q (%v): caught by %v, want %v", out, err, b, rerr, got, c.want)
			}
		})
	}
}
