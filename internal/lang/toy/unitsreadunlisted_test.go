package toy

import (
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
)

// A file sourced by a line the listing does not take (DepsCommand names only
// ". ./<path>.toy") is read (#1391): it is in no reach, so only the read
// record keeps it in the key.
func TestUnitsReadOfASourceLineTheListingLacks(t *testing.T) {
	dir := t.TempDir()
	for name, src := range map[string]string{
		"p/p.toy":         "one() {\n\techo 1\n}\n",
		"q/q.toy":         "two=2\n",
		"q/flags.env":     "flag=1\n",
		"p/bare_test.toy": ". q/q.toy\ntest_bare() {\n\t[ \"$two\" = 2 ]\n}\n",
		"p/data_test.toy": ". ./q/flags.env\ntest_data() {\n\t[ \"$flag\" = 1 ]\n}\n",
	} {
		fixture.WriteFile(t, filepath.Join(dir, name), src)
	}
	a := Toy{}.Units(0, nil)
	cmd := exec.Command(a.Argv[0], a.Argv[1:]...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("%s: %v", out, err)
	}

	m, err := Toy{}.ParseUnits(out)

	got := map[string]*lang.Reads{}
	for _, u := range m.Units {
		got[u.Test] = u.Read
	}
	want := map[string]*lang.Reads{
		"test_bare": {Files: []string{"q/q.toy"}},
		"test_data": {Files: []string{"q/flags.env"}},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("stdout %q: got %+v (%v), want %+v", out, got, err, want)
	}
}
