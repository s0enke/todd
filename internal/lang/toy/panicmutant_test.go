package toy

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// A mutant that makes a test panic is killed (#815), as Go counts a
// panicking test against a mutant: removing den=$2 divides by zero in the
// test's own shell.
func TestMutationKillsAMutantThatPanics(t *testing.T) {
	dir := t.TempDir()
	fixture.WriteFile(t, filepath.Join(dir, "calc.toy"), "div() {\n\tden=$2\n\tr=$(($1 / den))\n}\n")
	fixture.WriteFile(t, filepath.Join(dir, "calc_test.toy"), ". ./calc.toy\ntest_div() {\n\tdiv 6 2\n\t[ \"$r\" = 3 ]\n}\n")
	argv, report := Toy{}.Mutation(".", nil)
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = dir

	out, err := cmd.CombinedOutput()

	got, rerr := os.ReadFile(filepath.Join(dir, report))
	if want := "killed calc.toy 2 \tden=$2\nkilled calc.toy 3 \tr=$(($1 / den))\ncaught calc.toy 3 test_div\n"; err != nil || rerr != nil || withoutReads(got) != want {
		t.Errorf("run %q (%v), report %q (%v), want %q", out, err, got, rerr, want)
	}
}
