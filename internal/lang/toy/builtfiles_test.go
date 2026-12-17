package toy

import (
	"maps"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
)

// Toy's listing names the files a build compiles (#1409), as Go's GoFiles:
// each .toy file but a test file or a "#toy:build ignore" one, in every
// package.
func TestBuiltFiles(t *testing.T) {
	dir := t.TempDir()
	for name, src := range map[string]string{
		"calc.toy":         "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy":    ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
		"gen.toy":          "#toy:build ignore\ngen() {\n\t:\n}\n",
		"sub/sub.toy":      "sub() {\n\t:\n}\n",
		"sub/sub_test.toy": "test_sub() {\n\t:\n}\n",
		"notes.txt":        "no toy file\n",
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
	b, ok := any(Toy{}).(lang.BuiltFileser)
	if !ok {
		t.Fatal("Toy is no BuiltFileser")
	}

	got, err := b.BuiltFiles(stdout)

	if want := map[string]bool{"calc.toy": true, "sub/sub.toy": true}; err != nil || !maps.Equal(got, want) {
		t.Errorf("BuiltFiles = %v, %v; want %v", got, err, want)
	}
}
