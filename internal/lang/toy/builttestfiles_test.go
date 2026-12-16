package toy

import (
	"maps"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
)

// Toy's listing names the test files a test build compiles (#1410): each
// _test.toy file but a "#toy:build ignore" one, in every package. It exits
// 0, as the callers of the deps command check its exit.
func TestBuiltTestFiles(t *testing.T) {
	dir := t.TempDir()
	for name, src := range map[string]string{
		"calc.toy":         "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy":    ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
		"e2e_test.toy":     "#toy:build ignore\ntest_e2e() {\n\tfalse\n}\n",
		"sub/sub_test.toy": "test_sub() {\n\t:\n}\n",
	} {
		fixture.WriteFile(t, filepath.Join(dir, name), src)
	}
	argv := Toy{}.DepsCommand()
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = dir
	stdout, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	b, ok := any(Toy{}).(lang.BuiltTestFileser)
	if !ok {
		t.Fatal("Toy is no BuiltTestFileser")
	}

	got, err := b.BuiltTestFiles(stdout)

	if want := map[string]bool{"calc_test.toy": true, "sub/sub_test.toy": true}; err != nil || !maps.Equal(got, want) {
		t.Errorf("BuiltTestFiles = %v, %v; want %v", got, err, want)
	}
}
