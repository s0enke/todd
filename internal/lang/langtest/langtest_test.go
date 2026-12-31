package langtest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang/toy"
)

const (
	calc     = "add() {\n\techo $(($1 + $2))\n}\n"
	calcTest = ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
)

// module writes files into a new module dir and changes into it.
func module(t *testing.T, files map[string]string) string {
	t.Helper()
	mod := t.TempDir()
	files["go.mod"] = "module m\n"
	for name, content := range files {
		if err := write(filepath.Join(mod, name), content); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(mod)
	return mod
}

// A scenario's rows are one per step, each with the steps up to it the
// catalogue allows: a denied step's change is not on its tree. Each passes
// with toy.
func TestRows(t *testing.T) {
	module(t, map[string]string{
		"testdata/corpus/catalogue/g/s.yaml":    "g/s:\n  steps:\n    - {kind: edit, expect: allow, cause: red, after: red}\n    - {kind: edit, expect: deny, cause: over-implemented, after: red}\n",
		"testdata/corpus/toy/base/calc.yaml":    "files:\n  calc.toy: |\n    add() {\n    \techo $(($1 + $2))\n    }\n  calc_test.toy: |\n    . ./calc.toy\n    test_add() {\n    \t[ \"$(add 2 3)\" = 5 ]\n    }\n",
		"testdata/corpus/toy/fixtures/g/s.yaml": "base: calc\nsteps:\n  - {file: calc_test.toy, old: \"= 5\", new: \"= 6\"}\n  - {file: calc_test.toy, old: \"= 6\", new: \"= 5\"}\n",
	})

	rows, err := Rows("toy", []string{"g/s"})

	if err != nil || len(rows) != 2 || rows[0].Name != "g/s/step1" || rows[1].Name != "g/s/step2" || rows[1].Want != "red" {
		t.Fatalf("rows %+v, %v; want g/s/step1 and g/s/step2, after red", rows, err)
	}
	for _, r := range rows {
		if err := r.Check(toy.Toy{}, t.TempDir(), nil); err != nil {
			t.Errorf("%s: %v", r.Name, err)
		}
	}
}

// A corpus that can't be read gives no rows but an error: no module, no
// catalogue, no fixture, no base.
func TestRowsUnread(t *testing.T) {
	for _, tc := range []struct {
		name  string
		files map[string]string
	}{
		{"no catalogue", map[string]string{"testdata/corpus/toy/fixtures/g/s.yaml": "base: calc\n", "testdata/corpus/toy/base/calc.yaml": "files: {}\n"}},
		{"no fixture", map[string]string{"testdata/corpus/catalogue/g/s.yaml": "g/s: {}\n"}},
		{"no base", map[string]string{"testdata/corpus/catalogue/g/s.yaml": "g/s: {}\n", "testdata/corpus/toy/fixtures/g/s.yaml": "base: gone\n"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			module(t, tc.files)
			if rows, err := Rows("toy", []string{"g/s"}); err == nil {
				t.Errorf("rows %+v, no error", rows)
			}
		})
	}
	t.Run("no module", func(t *testing.T) {
		t.Chdir(t.TempDir())
		if rows, err := Rows("toy", []string{"g/s"}); err == nil {
			t.Errorf("rows %+v, no error", rows)
		}
	})
}

// A row whose tree gives another result is an error that names it; so is
// a tree that can't be written or changed, and a test command that can't
// run. A result with a cause compares as result/cause.
func TestCheck(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	tests := map[string]string{"calc.toy": calc, "calc_test.toy": calcTest}
	for _, tc := range []struct {
		name string
		row  Row
		dir  string
		exec string
		env  []string
		err  string // in the error; "" none
	}{
		{"green", Row{Name: "s/step1", Want: "green", Files: tests}, "", "", nil, ""},
		{"a cause", Row{Name: "s/step1", Want: "amber/zero-tests", Files: map[string]string{"calc.toy": calc}}, "", "", nil, ""},
		{"another result", Row{Name: "s/step2", Want: "red", Files: tests}, "", "", nil, `s/step2: after "green"`},
		{"a change", Row{Name: "s/step1", Want: "red", Files: tests, Changes: []corpus.Change{{File: "calc_test.toy", Old: "= 5", New: "= 6"}}}, "", "", nil, ""},
		{"a change that can't apply", Row{Want: "green", Files: tests, Changes: []corpus.Change{{File: "calc_test.toy"}}}, "", "", nil, "no old, append or write"},
		{"a change that can't be written", Row{Want: "green", Files: tests, Changes: []corpus.Change{{File: "calc.toy/x", Write: "y"}}}, "", "", nil, "not a directory"},
		{"no dir", Row{Want: "green", Files: tests}, file, "", nil, "mkdir"},
		{"no test command", Row{Want: "green", Files: tests}, "", "false", nil, "test command failed"},
		{"env", Row{Name: "s/step1", Want: "green", Files: map[string]string{"calc.toy": calc, "calc_test.toy": ". ./calc.toy\ntest_env() {\n\t[ \"$WANT\" = 1 ]\n}\n"}}, "", "", []string{"WANT=1"}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_EXEC", tc.exec)
			dir := tc.dir
			if dir == "" {
				dir = t.TempDir()
			}

			err := tc.row.Check(toy.Toy{}, dir, tc.env)

			if tc.err == "" && err != nil || tc.err != "" && (err == nil || !strings.Contains(err.Error(), tc.err)) {
				t.Errorf("got %v, want an error with %q", err, tc.err)
			}
		})
	}
}
