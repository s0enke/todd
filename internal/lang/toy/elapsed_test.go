package toy

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// Each unit of the coverage map has the time its test took, from its took
// record in microseconds: mutation runs are limited by it.
func TestUnitsElapsed(t *testing.T) {
	m, err := Toy{}.ParseUnits([]byte("ran calc.toy 2\ntook 1500\npass test_add\n"))
	if err != nil || len(m.Units) != 1 || m.Units[0].Elapsed != 1500*time.Microsecond {
		t.Errorf("got %+v (%v), want test_add took 1.5ms", m, err)
	}

	dir := t.TempDir()
	for name, src := range map[string]string{
		"calc.toy":      toyCalc,
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\ntest_wrong() {\n\t[ \"$(add 2 3)\" = 6 ]\n}\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	a := Toy{}.Units(time.Minute, nil)
	cmd := exec.Command(a.Argv[0], a.Argv[1:]...)
	cmd.Dir = dir
	stdout, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}

	m, err = Toy{}.ParseUnits(stdout)

	if err != nil || len(m.Units) != 2 || m.Units[0].Elapsed <= 0 || m.Units[1].Elapsed <= 0 {
		t.Errorf("stdout %q: got %+v (%v), want two units, each with its time", stdout, m, err)
	}
}
