package toy

import (
	"maps"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// A source line that ends the file without a newline is an import too
// (#1409): bash sources it all the same.
func TestTestDepDirsOfALastLineWithoutNewline(t *testing.T) {
	dir := t.TempDir()
	for name, src := range map[string]string{
		"calc_test.toy": "test_add() {\n\t:\n}\n. ./geo/geo.toy",
		"geo/geo.toy":   "area() {\n\t:\n}\n",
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

	got, err := Toy{}.TestDepDirs(stdout, ".")

	if want := map[string]bool{".": true, "geo": true}; err != nil || !maps.Equal(got, want) {
		t.Errorf("TestDepDirs(\".\") = %v, %v; want %v", got, err, want)
	}
}
