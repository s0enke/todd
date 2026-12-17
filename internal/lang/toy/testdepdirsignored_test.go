package toy

import (
	"maps"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// A build-ignored file that a built one sources still runs, and so does
// what it sources (#1409): the build constraint keeps it out of the build,
// not out of the files a test executes. A dir with built files and no
// test file links what those files source.
func TestTestDepDirsThroughAnIgnoredFile(t *testing.T) {
	dir := t.TempDir()
	for name, src := range map[string]string{
		"calc_test.toy": ". ./gen.toy\ntest_add() {\n\t:\n}\n",
		"gen.toy":       "#toy:build ignore\n. ./skip/skip.toy\n",
		"skip/skip.toy": "skip() {\n\t:\n}\n",
		"geo/geo.toy":   ". ./lib/lib.toy\narea() {\n\t:\n}\n",
		"lib/lib.toy":   "lib() {\n\t:\n}\n",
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

	for pkg, want := range map[string]map[string]bool{
		".":   {".": true, "skip": true},
		"geo": {"geo": true, "lib": true},
	} {
		if got, err := (Toy{}).TestDepDirs(stdout, pkg); err != nil || !maps.Equal(got, want) {
			t.Errorf("TestDepDirs(%q) = %v, %v; want %v", pkg, got, err, want)
		}
	}
}
