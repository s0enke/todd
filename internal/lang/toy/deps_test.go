package toy

import (
	"maps"
	"os/exec"
	"slices"
	"testing"
)

// A toy project is one package, ".", that links only itself.
func TestDeps(t *testing.T) {
	argv := Toy{}.DepsCommand()
	if len(argv) == 0 {
		t.Fatal("no deps command")
	}
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = t.TempDir()
	stdout, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}

	got, err := Toy{}.ParseDeps(stdout)

	want := map[string][]string{".": {"."}}
	if err != nil || !maps.EqualFunc(got, want, slices.Equal[[]string]) {
		t.Errorf("got %v (%v), want %v", got, err, want)
	}
}
