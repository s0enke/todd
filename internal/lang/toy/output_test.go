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

// What a test prints is not a record: neither the test command's nor the
// coverage map's.
func TestTestOutputIsNoRecord(t *testing.T) {
	dir := t.TempDir()
	for name, src := range map[string]string{
		"calc.toy":      toyCalc,
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\techo \"fail test_add\"\n\techo \"ran calc.toy 9\"\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run := func(argv []string) []byte {
		cmd := exec.Command(argv[0], argv[1:]...)
		cmd.Dir = dir
		stdout, err := cmd.Output()
		if err != nil {
			t.Fatal(err)
		}
		return stdout
	}

	tests := run(Toy{}.TestCommand(time.Minute))
	m, err := Toy{}.ParseUnits(run(Toy{}.Units(time.Minute, nil).Argv))

	ran := []lang.Block{{File: "calc.toy", From: 2, To: 2}, {File: "calc_test.toy", From: 3, To: 3}, {File: "calc_test.toy", From: 4, To: 4}, {File: "calc_test.toy", From: 5, To: 5}}
	if r, _ := (Toy{}).Parse(tests); r != lang.Green || err != nil || len(m.Units) != 1 || !reflect.DeepEqual(m.Units[0].Ran, ran) {
		t.Errorf("tests %q: %v; map %+v (%v), want green, test_add ran %+v", tests, r, m, err, ran)
	}
}
