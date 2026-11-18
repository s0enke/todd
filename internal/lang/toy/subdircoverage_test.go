package toy

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// Coverage of the package in dir (#769) counts the functions of that dir's
// production files only, not another package's.
func TestCoverageOfAPackage(t *testing.T) {
	for _, c := range []struct {
		dir   string
		tests []string
		want  []string
	}{
		{"geo", []string{"test_area"}, []string{"area"}},
		{".", []string{"test_add"}, []string{"add"}},
	} {
		t.Run(c.dir, func(t *testing.T) {
			dir := t.TempDir()
			for name, src := range map[string]string{
				"calc.toy":         "add() {\n\techo $(($1 + $2))\n}\n",
				"calc_test.toy":    ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
				"geo/geo.toy":      "area() {\n\techo $(($1 * $2))\n}\n",
				"geo/geo_test.toy": ". ./geo/geo.toy\ntest_area() {\n\t[ \"$(area 2 3)\" = 6 ]\n}\n",
			} {
				fixture.WriteFile(t, filepath.Join(dir, name), src)
			}
			argv, profile := Toy{}.Coverage(c.dir, c.tests)
			cmd := exec.Command(argv[0], argv[1:]...)
			cmd.Dir = dir
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("%s: %v", out, err)
			}
			b, err := os.ReadFile(filepath.Join(dir, profile))
			if err != nil {
				t.Fatal(err)
			}

			got, err := Toy{}.Covered(dir, c.dir, b)

			if err != nil || !slices.Equal(got, c.want) {
				t.Errorf("got %q (%v), want %q", got, err, c.want)
			}
		})
	}
}
