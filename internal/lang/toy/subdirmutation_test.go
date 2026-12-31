package toy

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
)

// A mutation run of the package in dir (#769) mutates only that dir's
// production files and runs only that package's tests against each mutant:
// not a passing test of another package that would kill one, nor the
// root's failing test, which would kill them all.
func TestMutationOfASubdirPackage(t *testing.T) {
	geo := "area() {\n\tx=$1\n\techo $(($1 * $2))\n}\n"
	for _, c := range []struct {
		name    string
		command func() ([]string, string)
		report  string
	}{
		{"mutation", func() ([]string, string) { return Toy{}.Mutation("geo", nil) },
			"survived geo/geo.toy 2 \tx=$1\nkilled geo/geo.toy 3 \techo $(($1 * $2))\ncaught geo/geo.toy 3 test_area\n"},
		{"named tests", func() ([]string, string) {
			return Toy{}.TestsMutation("geo", nil, []string{"test_area", "test_x", "test_broken"}, time.Minute)
		}, "survived geo/geo.toy 2 \tx=$1\nkilled geo/geo.toy 3 \techo $(($1 * $2))\ncaught geo/geo.toy 3 test_area\n"},
		{"mutant list", func() ([]string, string) { return Toy{}.MutantList("geo", nil) },
			"killed geo/geo.toy 2 \tx=$1\nkilled geo/geo.toy 3 \techo $(($1 * $2))\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			for name, src := range map[string]string{
				"calc.toy":         "add() {\n\techo $(($1 + $2))\n}\n",
				"calc_test.toy":    ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\ntest_broken() {\n\tfalse\n}\n",
				"e2e/e2e_test.toy": ". ./geo/geo.toy\ntest_x() {\n\tarea 1 1 >/dev/null\n\t[ \"$x\" = 1 ]\n}\n",
				"geo/geo.toy":      geo,
				"geo/geo_test.toy": ". ./geo/geo.toy\ntest_area() {\n\t[ \"$(area 2 3)\" = 6 ]\n}\n",
			} {
				fixture.WriteFile(t, filepath.Join(dir, name), src)
			}
			argv, report := c.command()
			cmd := exec.Command(argv[0], argv[1:]...)
			cmd.Dir = dir

			out, err := cmd.CombinedOutput()

			got, rerr := os.ReadFile(filepath.Join(dir, report))
			after, _ := os.ReadFile(filepath.Join(dir, "geo/geo.toy"))
			if err != nil || rerr != nil || withoutReads(got) != c.report || string(after) != geo {
				t.Errorf("run %q (%v), report %q (%v), geo/geo.toy after %q; want report %q, geo/geo.toy as before", out, err, got, rerr, after, c.report)
			}
		})
	}
}
