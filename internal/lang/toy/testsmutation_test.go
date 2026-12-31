package toy

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// A mutation run of only some tests runs those against each mutant, no
// other.
func TestTestsMutation(t *testing.T) {
	dir := t.TempDir()
	for name, src := range map[string]string{
		"calc.toy":      toyCalc,
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\ntest_other() {\n\ttouch other-ran\n}\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	argv, report := Toy{}.TestsMutation(".", nil, []string{"test_add"}, time.Minute)
	if len(argv) == 0 {
		t.Fatal("no mutation command")
	}
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = dir

	out, err := cmd.CombinedOutput()

	got, rerr := os.ReadFile(filepath.Join(dir, report))
	_, ran := os.Stat(filepath.Join(dir, "other-ran"))
	if want := "killed calc.toy 2 \techo $(($1 + $2))\ncaught calc.toy 2 test_add\n"; err != nil || rerr != nil || withoutReads(got) != want || ran == nil {
		t.Errorf("run %q (%v), report %q (%v), test_other ran: %v; want report %q, test_other not run", out, err, got, rerr, ran == nil, want)
	}
}
