package toy

import (
	"maps"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
)

// A units run of one test still lists every package of the project, one
// without tests too (#821, #769): the map keeps a package only while runs
// list it.
func TestPartialUnitsRunListsEveryPackage(t *testing.T) {
	dir := t.TempDir()
	for name, src := range map[string]string{
		"calc.toy":         "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy":    ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
		"e2e/e2e_test.toy": ". ./calc.toy\ntest_e2e() {\n\t[ \"$(add 1 1)\" = 2 ]\n}\n",
		"geo/geo.toy":      "area() {\n\techo $(($1 * $2))\n}\n",
	} {
		fixture.WriteFile(t, filepath.Join(dir, name), src)
	}
	a := Toy{}.Units(time.Minute, []lang.Unit{{Package: ".", Test: "test_add"}})
	cmd := exec.Command(a.Argv[0], a.Argv[1:]...)
	cmd.Dir = dir
	stdout, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}

	m, err := Toy{}.ParseUnits(stdout)

	want := map[string]string{".": ".", "e2e": "e2e", "geo": "geo"}
	if err != nil || len(m.Units) != 1 || !maps.Equal(m.Packages, want) {
		t.Errorf("units %v, packages %v (%v); want 1 unit and every package %v", m.Units, m.Packages, err, want)
	}
}
