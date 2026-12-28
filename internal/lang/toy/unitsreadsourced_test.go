package toy

import (
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
)

// A file a test file sources in a line of its own is linked, not read as
// text (#1391): the listing has it in the reach. One it sources in another
// way is read, as the listing does not name it, and so is one it sources and
// reads. A word with ".." in it that names a file leaves what the test read
// unknown: the name is not the file's path.
func TestUnitsReadOfASourcedFile(t *testing.T) {
	dir := t.TempDir()
	for name, src := range map[string]string{
		"p/p.toy":         "one() {\n\techo 1\n}\n",
		"p/linked.toy":    "two() {\n\techo 2\n}\n",
		"p/p_test.toy":    ". ./p/linked.toy\ntest_linked() {\n\t[ \"$(two)\" = 2 ]\n}\n",
		"p/text_test.toy": ". ./p/linked.toy\ntest_text() {\n\t[ -n \"$(cat p/linked.toy)\" ]\n}\n",
		"p/var_test.toy":  "f=p/p\n. \"./$f.toy\"\ntest_var() {\n\t[ \"$(one)\" = 1 ]\n}\n",
		"p/up_test.toy":   "test_up() {\n\t[ -n \"$(cat p/../top.txt)\" ]\n}\n",
		"p/dots_test.toy": "test_dots() {\n\t[ -n \"$(echo a..b)\" ]\n}\n",
		"top.txt":         "one\n",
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
		"test_linked": {},
		"test_text":   {Files: []string{"p/linked.toy"}},
		"test_var":    {Files: []string{"p/p.toy"}},
		"test_up":     nil,
		"test_dots":   {},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("stdout %q: got %+v (%v), want %+v", out, got, err, want)
	}
}
