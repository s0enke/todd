package toy

import (
	"maps"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
)

// The coverage map's run of toy tells that a unit broke by a panic, beside a
// failed check and a pass (#2096).
func TestMapRunTellsThatAUnitPanicked(t *testing.T) {
	dir := t.TempDir()
	fixture.WriteFile(t, filepath.Join(dir, "calc_test.toy"), "test_boom() {\n\texit 1\n}\ntest_fails() {\n\tfalse\n}\ntest_passes() {\n\ttrue\n}\n")
	argv := Toy{}.Units(time.Minute, nil).Argv
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = dir
	stdout, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}

	m, err := Toy{}.ParseUnits(stdout)

	got := map[string]string{}
	for _, u := range m.Units {
		got[u.Test] = u.Broke
	}
	if want := map[string]string{"test_boom": "panic", "test_fails": "", "test_passes": ""}; err != nil || !maps.Equal(got, want) {
		t.Errorf("broke %q (%v), want %q", got, err, want)
	}
}
