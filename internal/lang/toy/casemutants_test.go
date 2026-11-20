package toy

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// Toy mutates only statement lines (#877): a case's last ;; still parses
// once removed, but it is no statement, so it is no mutant; each branch's
// statement is one.
func TestMutantListLeavesOutCaseLines(t *testing.T) {
	kind := "kind() {\n\tcase $1 in\n\ta)\n\t\techo first\n\t\t;;\n\t*)\n\t\techo other\n\t\t;;\n\tesac\n}\n"
	dir := t.TempDir()
	for name, src := range map[string]string{"kind.toy": kind, "kind_test.toy": "test_ran() {\n\t:\n}\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	argv, report := Toy{}.MutantList(".", nil)
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = dir

	out, err := cmd.CombinedOutput()

	got, rerr := os.ReadFile(filepath.Join(dir, report))
	if want := "killed kind.toy 4 \t\techo first\nkilled kind.toy 7 \t\techo other\n"; err != nil || rerr != nil || string(got) != want {
		t.Errorf("run %q (%v), report %q (%v); want %q", out, err, got, rerr, want)
	}
}
