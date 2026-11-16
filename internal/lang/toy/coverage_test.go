package toy

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

// Coverage is coarse, as the coverage map is: the tests count as running
// every function of the production files.
func TestCoverage(t *testing.T) {
	dir := t.TempDir()
	for name, src := range map[string]string{
		"calc.toy":      toyCalc,
		"more.toy":      "pad() {\n\techo \"$1\"\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	argv, profile := Toy{}.Coverage(".", []string{"test_add"})
	if len(argv) == 0 {
		t.Fatal("no coverage command")
	}
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s: %v", out, err)
	}
	b, err := os.ReadFile(filepath.Join(dir, profile))
	if err != nil {
		t.Fatal(err)
	}

	got, err := Toy{}.Covered(dir, ".", b)

	if err != nil || !slices.Equal(got, []string{"add", "pad"}) {
		t.Errorf("got %q (%v), want add, pad", got, err)
	}
}
