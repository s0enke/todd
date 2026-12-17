package toy

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// A deleted file is not built (#1409): the catalogue can't state it, its
// steps only write and change files.
func TestBuiltFilesAfterADelete(t *testing.T) {
	dir := t.TempDir()
	fixture.WriteFile(t, filepath.Join(dir, "calc.toy"), "add() {\n\techo $(($1 + $2))\n}\n")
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

	if err != nil || !got["calc.toy"] || got["geo/geo.toy"] {
		t.Errorf("BuiltFiles = %v, %v; want calc.toy, not geo/geo.toy", got, err)
	}
}
