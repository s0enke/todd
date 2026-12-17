package toy

import (
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// A deleted file a test still sources is not built (#1409): the listing's
// sources record names it, its built records don't.
func TestBuiltFilesOfASourcedDeletedFile(t *testing.T) {
	dir := t.TempDir()
	fixture.WriteFile(t, filepath.Join(dir, "calc.toy"), "add() {\n\techo $(($1 + $2))\n}\n")
	fixture.WriteFile(t, filepath.Join(dir, "geo/geo_test.toy"), ". ./geo/geo.toy\ntest_area() {\n\t:\n}\n")
	fixture.WriteFile(t, filepath.Join(dir, "geo/geo.toy"), "area() {\n\techo $(($1 * $2))\n}\n")
	if err := os.Remove(filepath.Join(dir, "geo/geo.toy")); err != nil {
		t.Fatal(err)
	}
	argv := Toy{}.DepsCommand()
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = dir
	stdout, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}

	got, err := Toy{}.BuiltFiles(stdout)

	if want := map[string]bool{"calc.toy": true}; err != nil || !maps.Equal(got, want) {
		t.Errorf("BuiltFiles = %v, %v; want %v", got, err, want)
	}
}
