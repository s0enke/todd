package cycle

import (
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// A tree is code-unchanged since HEAD when it changes files and each is a
// code file that keeps its shape (Q85, #539). A new or deleted code file,
// or any other file, may change a test.
func TestCodeUnchangedSince(t *testing.T) {
	calc := "add() {\n\techo $(($1 + $2))\n}\n"
	test := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	comments := map[string]string{
		"calc.toy":      strings.Replace(calc, "add() {", "# add adds.\nadd() {", 1),
		"calc_test.toy": strings.Replace(test, "test_add() {", "# test_add adds.\ntest_add() {", 1),
	}
	with := func(files map[string]string) map[string]string {
		out := map[string]string{"calc.toy": comments["calc.toy"]}
		maps.Copy(out, files)
		return out
	}
	for _, c := range []struct {
		name      string
		write     map[string]string
		remove    []string
		mv        []string // a staged git mv: from, to
		unchanged bool
	}{
		{"comments only", comments, nil, nil, true},
		{"nothing changed", nil, nil, nil, false},
		{"a code change too", with(map[string]string{"zero.toy": "zero() {\n\techo 1\n}\n"}), nil, nil, false},
		{"a test change too", with(map[string]string{"calc_test.toy": strings.Replace(test, "add 2 3", "add 3 2", 1)}), nil, nil, false},
		{"a code file deleted too", comments, []string{"zero.toy"}, nil, false},
		{"a code file renamed away too", comments, nil, []string{"zero.toy", "zero.toy.bak"}, false},
		{"a new file too", with(map[string]string{"new.toy": "x=1\n"}), nil, nil, false},
		// Any other file may change a test: a config file, testdata, an embedded file.
		{"a config file too", with(map[string]string{"calc.conf": "strict\n"}), nil, nil, false},
		{"a new testdata file too", with(map[string]string{"testdata/golden.txt": "5\n"}), nil, nil, false},
		{"a doc file deleted too", comments, []string{"README.md"}, nil, false},
		{"a data file's comment too", with(map[string]string{"testdata/src.txt": ": calc\n# read as text\n"}), nil, nil, false},    // it parses as toy
		{"a testdata toy file's comment too", with(map[string]string{"testdata/src/a/a.toy": ": a\n# want x\n"}), nil, nil, false}, // never built
		{"an embedded file's comment too", with(map[string]string{"query.txt": ": calc\n# read as text\n"}), nil, nil, false},      // not testdata, parses as toy
	} {
		t.Run(c.name, func(t *testing.T) {
			root := fixture.Committed(t, map[string]string{
				"calc.conf": "lax\n", "calc.toy": calc, "calc_test.toy": test,
				"zero.toy": "zero() {\n\techo 0\n}\n", "README.md": "# calc\n", "testdata/src.txt": ": calc\n", "testdata/src/a/a.toy": ": a\n", "query.txt": ": calc\n",
			})
			for f, content := range c.write {
				fixture.WriteFile(t, filepath.Join(root, f), content)
			}
			for _, f := range c.remove {
				if err := os.Remove(filepath.Join(root, f)); err != nil {
					t.Fatal(err)
				}
			}
			if c.mv != nil {
				mv := exec.Command("git", "mv", c.mv[0], c.mv[1])
				mv.Dir = root
				if out, err := mv.CombinedOutput(); err != nil {
					t.Fatalf("git mv: %v\n%s", err, out)
				}
			}

			if got := CodeUnchangedSince(VCS, toyShaped{}, root, "HEAD"); got != c.unchanged {
				t.Errorf("got %v, want %v", got, c.unchanged)
			}
		})
	}
}

// Two versions of a code file are the same code when only formatting or
// comments differ (Q85). Code outside any function is code; a version
// that does not parse has no shape to compare.
func TestSameCode(t *testing.T) {
	calc := "add() {\n\techo $(($1 + $2))\n}\n"
	for _, c := range []struct {
		name, content string
		same          bool
	}{
		{"doc comment", strings.Replace(calc, "add() {", "# add adds.\nadd() {", 1), true},
		{"reformat", strings.Replace(calc, "$1 + $2", "$1+$2", 1), true},
		{"code outside any function", "x=1\n" + calc, false},
		{"new function", calc + "sub() {\n\techo $(($1 - $2))\n}\n", false},
		{"import", ". ./lib.toy\n" + calc, false},
		{"body", strings.Replace(calc, "$1 + $2", "$2 + $1", 1), false},
		{"does not parse", "add() {\n", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := SameCode(toyShaped{}, []byte(calc), []byte(c.content)); got != c.same {
				t.Errorf("got %v, want %v", got, c.same)
			}
		})
	}
}

// An edit keeps the code when the file it changes keeps its shape (Q85). A
// file the toolchain never builds is data a test may read, and a new file
// has no shape to keep.
func TestCodeUnchangedBy(t *testing.T) {
	calc := "add() {\n\techo $(($1 + $2))\n}\n"
	root := t.TempDir()
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), calc)
	fixture.WriteFile(t, filepath.Join(root, "testdata/calc.toy"), calc)
	comment := strings.Replace(calc, "add() {", "# add adds.\nadd() {", 1)
	for _, c := range []struct {
		name, file, content string
		want                bool
	}{
		{"comment", "calc.toy", comment, true},
		{"body", "calc.toy", strings.Replace(calc, "$1 + $2", "$2 + $1", 1), false},
		{"unbuilt", "testdata/calc.toy", comment, false},
		{"new file", "mul.toy", comment, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := CodeUnchangedBy(toyShaped{}, root, c.file, c.content); got != c.want {
				t.Errorf("got %v, want %v", got, c.want)
			}
		})
	}
}
