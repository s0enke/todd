package cycle

import (
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang/golang"
)

// The scope names, per package, what the cycle's production changes ask the
// mutation tool to mutate.
func TestScopeOf(t *testing.T) {
	calc := `package calc

var zero = 0

func Add(a, b int) int {
	return a + b
}

func Sub(a, b int) int {
	return a - b
}
`
	for _, c := range []struct {
		name          string
		file, content string
		want          map[string]Target
		lines         map[int]bool // of file
	}{
		{"changed line in a function", "calc/calc.go", strings.Replace(calc, "a + b", "b + a", 1),
			map[string]Target{"calc": {Funcs: []string{"Add"}}}, map[int]bool{6: true}},
		{"change outside any function: whole package", "calc/calc.go", strings.Replace(calc, "zero = 0", "zero = 1", 1),
			map[string]Target{"calc": {Whole: true}}, map[int]bool{3: true}},
		{"new file: whole package", "calc/mul.go", "package calc\n\nfunc Mul(a, b int) int { return a * b }\n",
			map[string]Target{"calc": {Whole: true}}, nil},
		// No line is left for a mutant to survive on (#153, Q61).
		{"only deleted lines: nothing to mutate", "calc/calc.go", strings.Replace(calc, "\nfunc Sub(a, b int) int {\n\treturn a - b\n}\n", "", 1),
			map[string]Target{}, map[int]bool{}},
		// What the shape leaves out counts as unchanged (#271).
		{"doc comment only: nothing to mutate", "calc/calc.go", strings.Replace(calc, "func Add", "// Add adds.\nfunc Add", 1),
			map[string]Target{}, map[int]bool{}},
		{"package comment only: nothing to mutate", "calc/calc.go", "// Package calc does sums.\n" + calc,
			map[string]Target{}, map[int]bool{}},
		{"reformatted body: nothing to mutate", "calc/calc.go", strings.Replace(calc, "a + b", "a+b", 1),
			map[string]Target{}, map[int]bool{}},
		{"a comment in one function, a body change in another", "calc/calc.go", strings.Replace(strings.Replace(calc, "a + b", "a + b // sum", 1), "a - b", "b - a", 1),
			map[string]Target{"calc": {Funcs: []string{"Sub"}}}, map[int]bool{10: true}},
		{"a body change in one function, a comment in a later one", "calc/calc.go", strings.Replace(strings.Replace(calc, "a + b", "b + a", 1), "a - b", "a - b // difference", 1),
			map[string]Target{"calc": {Funcs: []string{"Add"}}}, map[int]bool{6: true}},
		{"import added: whole package", "calc/calc.go", strings.Replace(calc, "\nvar zero", "\nimport _ \"embed\"\n\nvar zero", 1),
			map[string]Target{"calc": {Whole: true}}, map[int]bool{3: true, 4: true}},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := committed(t, map[string]string{"go.mod": "module calc\n", "calc/calc.go": calc})

			got, problem := ScopeOf(golang.Go{}, dir, "HEAD", c.file, c.content)

			if problem != "" {
				t.Fatal(problem)
			}
			if !maps.EqualFunc(got.Packages, c.want, func(a, b Target) bool {
				return a.Whole == b.Whole && strings.Join(a.Funcs, ",") == strings.Join(b.Funcs, ",")
			}) {
				t.Errorf("got %+v, want %+v", got.Packages, c.want)
			}
			if lines := got.Lines[c.file]; !maps.Equal(lines, c.lines) || (lines == nil) != (c.lines == nil) {
				t.Errorf("lines of %s: got %v, want %v", c.file, lines, c.lines)
			}
		})
	}
}

// Changes in several files of a package add up, in file order.
func TestScopeOfSeveralFiles(t *testing.T) {
	a := "package calc\n\nvar one = 1\n\nfunc Mul(a, b int) int {\n\treturn a * b\n}\n"
	calc := "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n\nfunc Sub(a, b int) int {\n\treturn a - b\n}\n"
	for _, c := range []struct {
		name    string
		a, calc string // new content of calc/a.go (on disk) and calc/calc.go
		want    Target
	}{
		{"functions of both", strings.Replace(a, "a * b", "b * a", 1), strings.Replace(calc, "a + b", "b + a", 1),
			Target{Funcs: []string{"Mul", "Add"}}},
		{"one change outside any function: whole package", strings.Replace(a, "one = 1", "one = 2", 1), strings.Replace(calc, "a + b", "b + a", 1),
			Target{Whole: true}},
		{"only deleted lines in the second", strings.Replace(a, "a * b", "b * a", 1), strings.Replace(calc, "\nfunc Sub(a, b int) int {\n\treturn a - b\n}\n", "", 1),
			Target{Funcs: []string{"Mul"}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := committed(t, map[string]string{"go.mod": "module calc\n", "calc/a.go": a, "calc/calc.go": calc})
			if err := os.WriteFile(filepath.Join(dir, "calc", "a.go"), []byte(c.a), 0o644); err != nil {
				t.Fatal(err)
			}

			got, problem := ScopeOf(golang.Go{}, dir, "HEAD", "calc/calc.go", c.calc)

			if problem != "" {
				t.Fatal(problem)
			}
			if g := got.Packages["calc"]; g.Whole != c.want.Whole || strings.Join(g.Funcs, ",") != strings.Join(c.want.Funcs, ",") {
				t.Errorf("got %+v, want %+v", g, c.want)
			}
		})
	}
}

// With neither version readable as code, the changed lines count as they
// are (#271): nothing tells comments from code.
func TestScopeOfUnparseable(t *testing.T) {
	dir := committed(t, map[string]string{"go.mod": "module calc\n", "calc/calc.go": "package calc\n\nfunc Add(\n"})

	got, problem := ScopeOf(golang.Go{}, dir, "HEAD", "calc/calc.go", "package calc\n\nfunc Add(a\n")

	if problem != "" {
		t.Fatal(problem)
	}
	if lines := got.Lines["calc/calc.go"]; !maps.Equal(lines, map[int]bool{3: true}) {
		t.Errorf("lines: got %v, want map[3:true]", lines)
	}
}

// A diff todd cannot make is a problem, not an empty scope.
func TestScopeOfProblem(t *testing.T) {
	dir := committed(t, map[string]string{"go.mod": "module calc\n", "calc/calc.go": "package calc\n"})
	t.Setenv("TMPDIR", filepath.Join(dir, "missing"))

	if _, problem := ScopeOf(golang.Go{}, dir, "HEAD", "calc/calc.go", "package calc\n\nvar x = 1\n"); problem == "" {
		t.Error("want a problem when the diff cannot be made")
	}
}

// committed writes files into a temp dir and commits them as HEAD.
func committed(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{
		{"init", "-q"},
		{"add", "."},
		{"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "-m", "start"},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	return dir
}

// A body change on a one-line function: the function's first and last
// line count as its own.
func TestScopeOfOneLineFunction(t *testing.T) {
	calc := "package calc\n\nfunc Mul(a, b int) int { return a * b }\n"
	dir := committed(t, map[string]string{"go.mod": "module calc\n", "calc/calc.go": calc})

	got, problem := ScopeOf(golang.Go{}, dir, "HEAD", "calc/calc.go", strings.Replace(calc, "a * b", "b * a", 1))

	if problem != "" {
		t.Fatal(problem)
	}
	if lines := got.Lines["calc/calc.go"]; !maps.Equal(lines, map[int]bool{3: true}) {
		t.Errorf("lines: got %v, want map[3:true]", lines)
	}
	if g := got.Packages["calc"]; strings.Join(g.Funcs, ",") != "Mul" || g.Whole {
		t.Errorf("got %+v, want Mul", got.Packages)
	}
}

// A file as it is at HEAD changes no line.
func TestChangedLinesUnchanged(t *testing.T) {
	dir := committed(t, map[string]string{"calc/calc.go": "package calc\n"})

	changed, problem := ChangedLines(dir, "HEAD", "calc/calc.go", "package calc\n")

	if problem != "" || changed == nil || len(changed) != 0 {
		t.Errorf("got %v, %q; want no changed line", changed, problem)
	}
}

// The diff of a file with HEAD does not depend on the working directory
// (#489): there, a linked worktree's .git names a gitdir the container does
// not mount, and a git that discovers it exits 128.
func TestChangedLinesIgnoresTheWorkingDirectorysGit(t *testing.T) {
	dir := committed(t, map[string]string{"calc/calc.go": "package calc\n"})
	cwd := t.TempDir()
	if err := os.WriteFile(filepath.Join(cwd, ".git"), []byte("gitdir: /nowhere/.git/worktrees/w\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(cwd)

	changed, problem := ChangedLines(dir, "HEAD", "calc/calc.go", "package calc\n\nvar x = 1\n")

	if problem != "" || !changed[3] {
		t.Errorf("got %v, %q; want line 3 changed", changed, problem)
	}
}

// A diff git cannot make is a problem, not an empty set of changed lines.
func TestChangedLinesGitDiffFails(t *testing.T) {
	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	dir := committed(t, map[string]string{"calc/calc.go": "package calc\n"})
	bin := t.TempDir() // a git whose diff fails
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte("#!/bin/sh\nif [ \"$1\" = diff ]; then exit 128; fi\nexec "+git+" \"$@\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	if _, problem := ChangedLines(dir, "HEAD", "calc/calc.go", "package calc\n\nvar x = 1\n"); problem == "" {
		t.Error("want a problem")
	}
}

// CodeClean asks git at root, not in the working dir: a tree is clean when
// its code files are the last commit's, with no new code file that is not
// ignored; without git it is not. Other files (docs, notes, config) don't
// count (#294): a dirty doc would keep the map of HEAD from being saved.
func TestCodeClean(t *testing.T) {
	for _, c := range []struct {
		name   string
		change func(dir string) error
		git    bool
		want   bool
	}{
		{"the last commit", func(string) error { return nil }, true, true},
		{"a file changed", func(dir string) error {
			return os.WriteFile(filepath.Join(dir, "calc", "calc.go"), []byte("package calc\n\nvar x = 1\n"), 0o644)
		}, true, false},
		{"a test file changed", func(dir string) error {
			return os.WriteFile(filepath.Join(dir, "calc", "calc_test.go"), []byte("package calc\n\nvar y = 1\n"), 0o644)
		}, true, false},
		{"a new file", func(dir string) error {
			return os.WriteFile(filepath.Join(dir, "calc", "mul.go"), []byte("package calc\n"), 0o644)
		}, true, false},
		{"an ignored new file", func(dir string) error {
			return os.WriteFile(filepath.Join(dir, "calc", "out.log"), []byte("x"), 0o644)
		}, true, true},
		{"a doc changed", func(dir string) error {
			return os.WriteFile(filepath.Join(dir, "README.md"), []byte("# calc, edited\n"), 0o644)
		}, true, true},
		{"a new doc", func(dir string) error {
			return os.WriteFile(filepath.Join(dir, "notes", "idea.md"), []byte("x"), 0o644)
		}, true, true},
		{"no git", func(string) error { return nil }, false, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			if c.git {
				dir = committed(t, map[string]string{".gitignore": "*.log\n", "README.md": "# calc\n", "calc/calc.go": "package calc\n", "calc/calc_test.go": "package calc\n", "notes/.keep": ""})
			}
			if err := c.change(dir); err != nil {
				t.Fatal(err)
			}
			t.Chdir(t.TempDir())

			if got := CodeClean(golang.Go{}, dir, "HEAD"); got != c.want {
				t.Errorf("got %v, want %v", got, c.want)
			}
		})
	}
}

// The changed production files are those that differ from HEAD and the new
// ones not ignored, as on disk, whatever other files changed too, with the
// file of the cycle as it is to be.
func TestChangedProduction(t *testing.T) {
	dir := committed(t, map[string]string{
		"go.mod": "module calc\n", "calc/calc.go": "package calc\n", "calc/calc_test.go": "package calc\n", "calc/sub.go": "package calc\n",
	})
	for name, content := range map[string]string{
		"calc/calc_test.go": "package calc\n\nvar y = 1\n",
		"calc/sub.go":       "package calc\n\nvar z = 1\n",
		"calc/mul.go":       "package calc\n",
		"calc/notes.txt":    "x",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	got := ChangedProduction(golang.Go{}, dir, "HEAD", "calc/calc.go", "package calc\n\nvar x = 1\n")

	want := map[string]string{
		"calc/calc.go": "package calc\n\nvar x = 1\n",
		"calc/sub.go":  "package calc\n\nvar z = 1\n",
		"calc/mul.go":  "package calc\n",
	}
	if !maps.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
