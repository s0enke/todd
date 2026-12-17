package toy

import (
	"maps"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
)

// A package's tests link its own dir and every dir a built file of it
// sources, through what those files source in turn (#1409): toy's import
// is a line ". ./<path>.toy", relative to the root; files may import each
// other (geo and lib). A build-ignored file is no starting point of its
// own: its imports count only when a reached file sources it
// (TestTestDepDirsThroughAnIgnoredFile). A dir with no .toy file links
// nothing.
func TestTestDepDirs(t *testing.T) {
	dir := t.TempDir()
	for name, src := range map[string]string{
		"calc.toy":             "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy":        ". ./geo/geo.toy\n. ./calc.toy\ntest_add() {\n\t:\n}\n",
		"gen.toy":              "#toy:build ignore\n. ./skip/skip.toy\n",
		"geo/geo.toy":          ". ./lib/lib.toy\narea() {\n\t:\n}\n",
		"lib/lib.toy":          ". ./geo/geo.toy\nlib() {\n\t:\n}\n",
		"other/other.toy":      "other() {\n\t:\n}\n",
		"other/other_test.toy": ". ./other/other.toy\ntest_other() {\n\t:\n}\n",
		"skip/skip.toy":        "skip() {\n\t:\n}\n",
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
	d, ok := any(Toy{}).(lang.TestDepDirser)
	if !ok {
		t.Fatal("Toy is no TestDepDirser")
	}

	for pkg, want := range map[string]map[string]bool{
		".":     {".": true, "geo": true, "lib": true},
		"other": {"other": true},
		"none":  {},
	} {
		if got, err := d.TestDepDirs(stdout, pkg); err != nil || !maps.Equal(got, want) {
			t.Errorf("TestDepDirs(%q) = %v, %v; want %v", pkg, got, err, want)
		}
	}
}
