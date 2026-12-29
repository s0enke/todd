package toy

import (
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
)

// A run of a whole package that no built file is in fails its build (#2201),
// as go test does for a package whose files are all excluded. A package with
// a built file, or with a test file only, has no such record.
func TestUnitsCommandOfAPackageWithoutBuiltFiles(t *testing.T) {
	dir := t.TempDir()
	for name, src := range map[string]string{
		"calc_test.toy":    "test_add() {\n\t:\n}\n",
		"e2e/e2e_test.toy": "test_e2e() {\n\t:\n}\n",
		"gen/gen.toy":      "#toy:build ignore\ngen() {\n\t:\n}\n",
		"geo/a.toy":        "#toy:build ignore\narea() {\n\t:\n}\n",
		"geo/geo.toy":      "area() {\n\t:\n}\n",
	} {
		fixture.WriteFile(t, filepath.Join(dir, name), src)
	}
	const all = "pass test_add\npackage e2e\npass test_e2e\npackage gen\npackage geo\n"
	for _, c := range []struct {
		name  string
		units []lang.Unit
		want  string
	}{
		{"all files excluded", []lang.Unit{{Package: "gen"}}, all + "package gen\nbuild-failed gen\n"},
		{"no such dir, beside a package with a built file", []lang.Unit{{Package: "geo"}, {Package: "gone"}}, all + "package gone\nbuild-failed gone\n"},
		{"a built file and an excluded one", []lang.Unit{{Package: "geo"}}, all},
		{"a test file only", []lang.Unit{{Package: "e2e"}}, all},
		{"a named test of it", []lang.Unit{{Package: "gen", Test: "test_gen"}, {Package: "."}}, all},
	} {
		t.Run(c.name, func(t *testing.T) {
			argv := Toy{}.UnitsCommand(func([]lang.Unit) time.Duration { return 0 }, c.units)
			cmd := exec.Command(argv[0], argv[1:]...)
			cmd.Dir = dir

			stdout, err := cmd.Output()

			if err != nil || string(stdout) != c.want {
				t.Errorf("stdout %q (%v), want %q", stdout, err, c.want)
			}
		})
	}
}
