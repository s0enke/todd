package toy

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// A mutant that does not parse is no mutant, as Go's mutation tools drop
// one that does not compile (Q101, #840): removing an if or its fi leaves
// no record, not a survivor.
func TestMutationSkipsUnbuiltMutant(t *testing.T) {
	sign := "sign() {\n\tif [ \"$1\" -lt 0 ]; then\n\t\techo -1\n\tfi\n}\n"
	dir := t.TempDir()
	for name, src := range map[string]string{
		"sign.toy":      sign,
		"sign_test.toy": ". ./sign.toy\ntest_sign() {\n\t[ \"$(sign -5)\" = -1 ]\n}\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	argv, report := Toy{}.Mutation(".", nil)
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = dir

	out, err := cmd.CombinedOutput()

	got, rerr := os.ReadFile(filepath.Join(dir, report))
	want := "killed sign.toy 3 \t\techo -1\ncaught sign.toy 3 test_sign\n"
	if err != nil || rerr != nil || withoutReads(got) != want {
		t.Errorf("run %q (%v), report %q (%v); want %q", out, err, got, rerr, want)
	}
}
