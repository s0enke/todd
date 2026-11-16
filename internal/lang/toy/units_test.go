package toy

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// The coverage map is coarse on purpose: a toy test sources the production
// files, so each test counts as running every line of each of them. Units
// runs all tests, or only those of the given units.
func TestUnits(t *testing.T) {
	dir := t.TempDir()
	for name, src := range map[string]string{
		"calc.toy":      toyCalc,
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\ntest_wrong() {\n\t[ \"$(add 2 3)\" = 6 ]\n}\n",
		"more_test.toy": ". ./calc.toy\ntest_more() {\n\t[ \"$(add 1 1)\" = 2 ]\n}\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	ran := []lang.Block{{File: "calc.toy", From: 1, To: 3}}
	unit := func(test string, failed bool) lang.Unit {
		return lang.Unit{Package: ".", Test: test, Ran: ran, Failed: failed}
	}
	for _, c := range []struct {
		name string
		only []lang.Unit
		want []lang.Unit
	}{
		{"all", nil, []lang.Unit{unit("test_add", false), unit("test_wrong", true), unit("test_more", false)}},
		{"only two", []lang.Unit{{Package: ".", Test: "test_add"}, {Package: ".", Test: "test_more"}},
			[]lang.Unit{unit("test_add", false), unit("test_more", false)}},
	} {
		t.Run(c.name, func(t *testing.T) {
			a := Toy{}.Units(time.Minute, c.only)
			if a == nil || len(a.Argv) == 0 {
				t.Fatalf("no analysis: %+v", a)
			}
			cmd := exec.Command(a.Argv[0], a.Argv[1:]...)
			cmd.Dir = dir
			stdout, err := cmd.Output()
			if err != nil {
				t.Fatal(err)
			}

			m, err := Toy{}.ParseUnits(stdout)

			want := lang.CoverageMap{Units: c.want, Packages: map[string]string{".": "."}}
			if err != nil || !reflect.DeepEqual(m, want) {
				t.Errorf("stdout %q: got %+v (%v), want %+v", stdout, m, err, want)
			}
		})
	}
}
