package toy

import (
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
)

// Each unit of the coverage map says which files it read and which dirs it
// listed: those its trace names, also at its test file's top (#1391). It
// can't tell for a test whose files use an input redirect or a cd: the trace
// does not name what they read.
func TestUnitsRead(t *testing.T) {
	dir := t.TempDir()
	for name, src := range map[string]string{
		"calc.toy": toyCalc,
		"calc_test.toy": ". ./calc.toy\ntop=$(cat top.txt)\n" +
			"test_text() {\n\t[ \"$(cat \"$PWD/q/q.toy\")\" = hello ]\n}\n" +
			"test_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n" +
			"test_list() {\n\t[ -n \"$(ls ./q/)\" ]\n}\n" +
			"test_root() {\n\tls ./ >/dev/null\n}\n",
		"redirect_test.toy": "test_redirect() {\n\tread -r v < top.txt\n}\n",
		"cd_test.toy":       "test_cd() {\n\t(cd q && cat q.toy)\n}\n",
		"top.txt":           "one\n",
		"q/q.toy":           "hello\n",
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
		if u.Read != nil {
			slices.Sort(u.Read.Files)
		}
		got[u.Test] = u.Read
	}
	want := map[string]*lang.Reads{
		"test_text":     {Files: []string{"calc.toy", "calc_test.toy", "q/q.toy", "top.txt"}},
		"test_add":      {Files: []string{"calc.toy", "calc_test.toy", "top.txt"}},
		"test_list":     {Files: []string{"calc.toy", "calc_test.toy", "top.txt"}, Dirs: []string{"q"}},
		"test_root":     {Files: []string{"calc.toy", "calc_test.toy", "top.txt"}, Dirs: []string{"."}},
		"test_redirect": nil,
		"test_cd":       nil,
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("stdout %q: got %+v (%v), want %+v", out, got, err, want)
	}
}
