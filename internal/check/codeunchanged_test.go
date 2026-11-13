package check

import (
	"encoding/json"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// A code-unchanged edit (Q85) is allowed at once: only formatting or
// comments Go does not act on change, so no test can change and no tool
// runs. A comment Go acts on is code: that edit is judged as before.
func TestCodeUnchangedEditRunsNothing(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	calc := "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n"
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      calc,
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
	})
	for _, c := range []struct {
		name, content string
		unchanged     bool
	}{
		{"doc comment", strings.Replace(calc, "func Add", "// Add adds.\nfunc Add", 1), true},
		{"reformat and comment", strings.Replace(calc, "\treturn a + b", "\t// the sum\n\treturn a+b // of both", 1), true},
		{"directive", strings.Replace(calc, "func Add", "//go:noinline\nfunc Add", 1), false},
		{"new function", calc + "\nfunc Sub(a, b int) int { return a - b }\n", false},
		{"import", strings.Replace(calc, "package calc\n", "package calc\n\nimport _ \"fmt\"\n", 1), false},
		{"body", strings.Replace(calc, "a + b", "b + a", 1), false},
	} {
		t.Run(c.name, func(t *testing.T) {
			conf := runner.LoadConfig()
			conf.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

			got := Check(golang.Go{}, conf, root, "calc.go", c.content)

			if unchanged := got.Verdict == "allow" && got.Cause == "code-unchanged"; unchanged != c.unchanged {
				t.Errorf("got %s %q (reason %q), want code-unchanged: %v", got.Verdict, got.Cause, got.Reason, c.unchanged)
			}
			if runs := toolRuns(t, conf.Metrics); c.unchanged && runs != 0 {
				t.Errorf("%d tool runs, want none", runs)
			}
		})
	}
}

// A code-unchanged edit to a test file is ignored too (Q85, #538).
func TestCodeUnchangedTestEditRunsNothing(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	test := "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
		"calc_test.go": test,
	})
	conf := runner.LoadConfig()
	conf.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

	got := Check(golang.Go{}, conf, root, "calc_test.go", strings.Replace(test, "func TestAdd", "// TestAdd adds two ints.\nfunc TestAdd", 1))

	if got.Verdict != "allow" || got.Cause != "code-unchanged" {
		t.Errorf("got %s %q (reason %q), want allow code-unchanged", got.Verdict, got.Cause, got.Reason)
	}
	if runs := toolRuns(t, conf.Metrics); runs != 0 {
		t.Errorf("%d tool runs, want none", runs)
	}
}

// A checkpoint whose changed code files all keep their shape since HEAD
// allows code-unchanged and runs nothing (Q85, #539). A new or deleted code
// file, or any code change, is judged as before.
func TestCheckpointCodeUnchanged(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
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
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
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
			conf := runner.LoadConfig()
			conf.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

			got := CheckTree(golang.Go{}, conf, root, "HEAD")

			if unchanged := got.Verdict == "allow" && got.Cause == "code-unchanged"; unchanged != c.unchanged {
				t.Errorf("got %s %q (reason %q), want code-unchanged: %v", got.Verdict, got.Cause, got.Reason, c.unchanged)
			}
			if runs := toolRuns(t, conf.Metrics); c.unchanged && runs != 0 {
				t.Errorf("%d tool runs, want none", runs)
			}
		})
	}
}

// A Go file the go tool never builds (under testdata) is data a test may
// read, comments included: a comment edit there is no code-unchanged edit.
func TestCodeUnchangedNotForUnbuiltFiles(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"go.mod":              "module example.com/calc\n\ngo 1.24\n",
		"calc.go":             "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
		"calc_test.go":        "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
		"testdata/src/a/a.go": "package a\n",
	})

	if got := Check(golang.Go{}, runner.LoadConfig(), root, "testdata/src/a/a.go", "package a\n\n// want \"x\"\n"); got.Cause == "code-unchanged" {
		t.Errorf("got %+v, want it judged", got)
	}
	// An adapter that cannot tell (no lang.Unbuilt) sees code like any other.
	if got := Check(fixture.Vendoring{Language: golang.Go{}}, runner.LoadConfig(), root, "testdata/src/a/a.go", "package a\n\n// want \"x\"\n"); got.Cause != "code-unchanged" {
		t.Errorf("an adapter without Unbuilt: got %+v, want code-unchanged", got)
	}
}

// A file that does not parse, before or after the edit, has no shape to
// compare: the edit is judged as before.
func TestCodeUnchangedNeedsParsingFiles(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"go.mod":   "module example.com/calc\n\ngo 1.24\n",
		"calc.go":  "package calc\n\nfunc Add(a, b int) int {\n\treturn a +\n}\n",
		"other.go": "package calc\n",
	})

	if got := Check(golang.Go{}, runner.LoadConfig(), root, "calc.go", "package calc\n\nfunc Add(a, b int) int {\n\treturn a -\n}\n"); got.Cause == "code-unchanged" {
		t.Errorf("got %+v, want it judged", got)
	}
}

// toolRuns counts the tool runs in metrics file path; no file, none.
func toolRuns(t *testing.T, path string) int {
	t.Helper()
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return 0
	}
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for d := json.NewDecoder(strings.NewReader(string(b))); d.More(); {
		var rec struct{ Msg string }
		if err := d.Decode(&rec); err != nil {
			t.Fatal(err)
		}
		if rec.Msg == "tool run" {
			n++
		}
	}
	return n
}
