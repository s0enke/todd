package cycle

import (
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/golang"
)

// A tree is code-unchanged since HEAD when it changes files and each is a
// code file that keeps its shape (Q85, #539). A new or deleted code file,
// or any other file, may change a test.
func TestCodeUnchangedSinceHead(t *testing.T) {
	calc := "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n"
	test := "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"
	comments := map[string]string{
		"calc.go":      strings.Replace(calc, "func Add", "// Add adds.\nfunc Add", 1),
		"calc_test.go": strings.Replace(test, "func TestAdd", "// TestAdd adds.\nfunc TestAdd", 1),
	}
	with := func(files map[string]string) map[string]string {
		out := map[string]string{"calc.go": comments["calc.go"]}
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
		{"a code change too", with(map[string]string{"zero.go": "package calc\n\nfunc Zero() int { return 1 }\n"}), nil, nil, false},
		{"a test change too", with(map[string]string{"calc_test.go": strings.Replace(test, "Add(2, 3)", "Add(3, 2)", 1)}), nil, nil, false},
		{"a code file deleted too", comments, []string{"zero.go"}, nil, false},
		{"a code file renamed away too", comments, nil, []string{"zero.go", "zero.go.bak"}, false},
		{"a new file too", with(map[string]string{"new.go": "package calc\n"}), nil, nil, false},
		// Any other file may change a test: go.mod, testdata, an embedded file.
		{"go.mod too", with(map[string]string{"go.mod": "module example.com/calc\n\ngo 1.25\n"}), nil, nil, false},
		{"a new testdata file too", with(map[string]string{"testdata/golden.txt": "5\n"}), nil, nil, false},
		{"a doc file deleted too", comments, []string{"README.md"}, nil, false},
		{"a data file's comment too", with(map[string]string{"testdata/src.txt": "package calc\n\n// read as text\n"}), nil, nil, false},      // it parses as Go
		{"a testdata Go file's comment too", with(map[string]string{"testdata/src/a/a.go": "package a\n\n// want \"x\"\n"}), nil, nil, false}, // go never builds it
		{"an embedded file's comment too", with(map[string]string{"query.txt": "package calc\n\n// read as text\n"}), nil, nil, false},        // not testdata, parses as Go
	} {
		t.Run(c.name, func(t *testing.T) {
			root := fixture.Committed(t, map[string]string{
				"go.mod": "module example.com/calc\n\ngo 1.24\n", "calc.go": calc, "calc_test.go": test,
				"zero.go": "package calc\n\nfunc Zero() int { return 0 }\n", "README.md": "# calc\n", "testdata/src.txt": "package calc\n", "testdata/src/a/a.go": "package a\n", "query.txt": "package calc\n",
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

			if got := CodeUnchangedSince(golang.Go{}, root, "HEAD"); got != c.unchanged {
				t.Errorf("got %v, want %v", got, c.unchanged)
			}
		})
	}
}

// Two versions of a code file are the same code when only formatting or
// comments Go does not act on differ (Q85). A comment Go acts on is code;
// a version that does not parse has no shape to compare.
func TestSameCode(t *testing.T) {
	calc := "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n"
	for _, c := range []struct {
		name, content string
		same          bool
	}{
		{"doc comment", strings.Replace(calc, "func Add", "// Add adds.\nfunc Add", 1), true},
		{"reformat and comment", strings.Replace(calc, "\treturn a + b", "\t// the sum\n\treturn a+b // of both", 1), true},
		{"directive", strings.Replace(calc, "func Add", "//go:noinline\nfunc Add", 1), false},
		{"new function", calc + "\nfunc Sub(a, b int) int { return a - b }\n", false},
		{"import", strings.Replace(calc, "package calc\n", "package calc\n\nimport _ \"fmt\"\n", 1), false},
		{"body", strings.Replace(calc, "a + b", "b + a", 1), false},
		{"does not parse", "package calc\n\nfunc Add(", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := SameCode(golang.Go{}, []byte(calc), []byte(c.content)); got != c.same {
				t.Errorf("got %v, want %v", got, c.same)
			}
		})
	}
}

// An edit keeps the code when the file it changes keeps its shape (Q85). A
// file the go tool never builds is data a test may read, and a new file has
// no shape to keep.
func TestCodeUnchangedBy(t *testing.T) {
	calc := "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n"
	root := t.TempDir()
	fixture.WriteFile(t, filepath.Join(root, "calc.go"), calc)
	fixture.WriteFile(t, filepath.Join(root, "testdata/calc.go"), calc)
	comment := strings.Replace(calc, "func Add", "// Add adds.\nfunc Add", 1)
	for _, c := range []struct {
		name, file, content string
		want                bool
	}{
		{"comment", "calc.go", comment, true},
		{"body", "calc.go", strings.Replace(calc, "a + b", "b + a", 1), false},
		{"unbuilt", "testdata/calc.go", comment, false},
		{"new file", "mul.go", comment, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := CodeUnchangedBy(golang.Go{}, root, c.file, c.content); got != c.want {
				t.Errorf("got %v, want %v", got, c.want)
			}
		})
	}
}
