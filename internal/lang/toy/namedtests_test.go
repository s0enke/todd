package toy

import (
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// The named tests command runs only the test_ functions it names, in any
// test file; none if it names none.
func TestNamedTestsCommand(t *testing.T) {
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
	for _, c := range []struct {
		tests  []string
		stdout string
	}{
		{[]string{"test_more", "test_wrong"}, "fail test_wrong\npass test_more\n"},
		{nil, ""},
	} {
		argv := Toy{}.NamedTestsCommand(time.Minute, c.tests)
		if len(argv) == 0 {
			t.Fatalf("%v: no command", c.tests)
		}
		cmd := exec.Command(argv[0], argv[1:]...)
		cmd.Dir = dir

		stdout, err := cmd.Output()

		if err != nil || string(stdout) != c.stdout {
			t.Errorf("%v: stdout %q (%v), want %q", c.tests, stdout, err, c.stdout)
		}
	}
}

// Each record is a unit of package ".": whether that test passed.
func TestUnitResults(t *testing.T) {
	got := Toy{}.UnitResults([]byte("pass test_add\nfail test_wrong\n"))

	want := map[lang.UnitID]bool{{".", "test_add"}: true, {".", "test_wrong"}: false}
	if !maps.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
