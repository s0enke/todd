package cycle

import (
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// toyShaped is toy whose shape leaves out blanks in function bodies, as
// Go's leaves out formatting (#271, Q85), with a file's ". " lines its
// imports, apart from its skeleton. Files under testdata are unbuilt, as
// Go's.
type toyShaped struct{ toy.Toy }

func (k toyShaped) Shape(src []byte) (lang.Shape, error) {
	s, err := k.Toy.Shape(src)
	skeleton, imports := "", ""
	for line := range strings.Lines(s.Skeleton) {
		if strings.HasPrefix(line, ". ") {
			imports += line
		} else {
			skeleton += line
		}
	}
	s.Skeleton, s.Imports = skeleton, imports
	for name, f := range s.Funcs {
		f.Body = strings.Join(strings.Fields(f.Body), "")
		s.Funcs[name] = f
	}
	return s, err
}

func (toyShaped) Unbuilt(path string) bool {
	return slices.Contains(strings.Split(path, "/"), "testdata")
}

// toyOneLine is toyShaped whose functions span only their body lines: a
// function of one body line spans one line, as Go's one-line function.
type toyOneLine struct{ toyShaped }

func (k toyOneLine) Shape(src []byte) (lang.Shape, error) {
	s, err := k.toyShaped.Shape(src)
	for name, f := range s.Funcs {
		f.From, f.To = f.From+1, f.To-1
		s.Funcs[name] = f
	}
	return s, err
}

// The scope names, per package, what the cycle's production changes ask the
// mutation tool to mutate.
func TestScopeOf(t *testing.T) {
	calc := "zero=0\nadd() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	for _, c := range []struct {
		name          string
		file, content string
		want          map[string]Target
		lines         map[int]bool // of file
	}{
		{"changed line in a function", "calc/calc.toy", strings.Replace(calc, "$1 + $2", "$2 + $1", 1),
			map[string]Target{"calc": {Funcs: []string{"add"}}}, map[int]bool{3: true}},
		{"change outside any function: whole package", "calc/calc.toy", strings.Replace(calc, "zero=0", "zero=1", 1),
			map[string]Target{"calc": {Whole: true}}, map[int]bool{1: true}},
		{"new file: whole package", "calc/mul.toy", "mul() {\n\techo $(($1 * $2))\n}\n",
			map[string]Target{"calc": {Whole: true}}, nil},
		// No line is left for a mutant to survive on (#153, Q61).
		{"only deleted lines: nothing to mutate", "calc/calc.toy", strings.Replace(calc, "sub() {\n\techo $(($1 - $2))\n}\n", "", 1),
			map[string]Target{}, map[int]bool{}},
		// What the shape leaves out counts as unchanged (#271).
		{"doc comment only: nothing to mutate", "calc/calc.toy", strings.Replace(calc, "add() {", "# add adds.\nadd() {", 1),
			map[string]Target{}, map[int]bool{}},
		{"package comment only: nothing to mutate", "calc/calc.toy", "# calc does sums.\n" + calc,
			map[string]Target{}, map[int]bool{}},
		{"reformatted body: nothing to mutate", "calc/calc.toy", strings.Replace(calc, "$1 + $2", "$1+$2", 1),
			map[string]Target{}, map[int]bool{}},
		{"a reformat in one function, a body change in another", "calc/calc.toy", strings.Replace(strings.Replace(calc, "$1 + $2", "$1+$2", 1), "$1 - $2", "$2 - $1", 1),
			map[string]Target{"calc": {Funcs: []string{"sub"}}}, map[int]bool{6: true}},
		{"a body change in one function, a reformat in a later one", "calc/calc.toy", strings.Replace(strings.Replace(calc, "$1 + $2", "$2 + $1", 1), "$1 - $2", "$1-$2", 1),
			map[string]Target{"calc": {Funcs: []string{"add"}}}, map[int]bool{3: true}},
		{"import added: whole package", "calc/calc.toy", ". ./lib.toy\n" + calc,
			map[string]Target{"calc": {Whole: true}}, map[int]bool{1: true}},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := committed(t, map[string]string{"calc/calc.toy": calc})

			got, problem := ScopeOf(toyShaped{}, dir, Rev("HEAD"), c.file, c.content), ""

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
	a := "one=1\nmul() {\n\techo $(($1 * $2))\n}\n"
	calc := "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	for _, c := range []struct {
		name    string
		a, calc string // new content of calc/a.toy (on disk) and calc/calc.toy
		want    Target
	}{
		{"functions of both", strings.Replace(a, "$1 * $2", "$2 * $1", 1), strings.Replace(calc, "$1 + $2", "$2 + $1", 1),
			Target{Funcs: []string{"mul", "add"}}},
		{"one change outside any function: whole package", strings.Replace(a, "one=1", "one=2", 1), strings.Replace(calc, "$1 + $2", "$2 + $1", 1),
			Target{Whole: true}},
		{"only deleted lines in the second", strings.Replace(a, "$1 * $2", "$2 * $1", 1), strings.Replace(calc, "sub() {\n\techo $(($1 - $2))\n}\n", "", 1),
			Target{Funcs: []string{"mul"}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := committed(t, map[string]string{"calc/a.toy": a, "calc/calc.toy": calc})
			if err := os.WriteFile(filepath.Join(dir, "calc", "a.toy"), []byte(c.a), 0o644); err != nil {
				t.Fatal(err)
			}

			got, problem := ScopeOf(toyShaped{}, dir, Rev("HEAD"), "calc/calc.toy", c.calc), ""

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
	dir := committed(t, map[string]string{"calc/calc.toy": "add() {\n\techo 1\n"})

	got, problem := ScopeOf(toyShaped{}, dir, Rev("HEAD"), "calc/calc.toy", "add() {\n\techo 2\n"), ""

	if problem != "" {
		t.Fatal(problem)
	}
	if lines := got.Lines["calc/calc.toy"]; !maps.Equal(lines, map[int]bool{2: true}) {
		t.Errorf("lines: got %v, want map[2:true]", lines)
	}
}

// The scope needs no temp file for its diff (#555): with no temp dir, the
// added line still counts.
func TestScopeOfNeedsNoTempDir(t *testing.T) {
	dir := committed(t, map[string]string{"calc/calc.toy": ": calc\n"})
	t.Setenv("TMPDIR", filepath.Join(dir, "missing"))

	got, problem := ScopeOf(toyShaped{}, dir, Rev("HEAD"), "calc/calc.toy", ": calc\nx=1\n"), ""

	if problem != "" || !maps.Equal(got.Lines["calc/calc.toy"], map[int]bool{2: true}) {
		t.Errorf("got %v, %q; want line 2 changed", got.Lines, problem)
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
	calc := "mul() {\n\techo $(($1 * $2))\n}\n"
	dir := committed(t, map[string]string{"calc/calc.toy": calc})

	got, problem := ScopeOf(toyOneLine{}, dir, Rev("HEAD"), "calc/calc.toy", strings.Replace(calc, "$1 * $2", "$2 * $1", 1)), ""

	if problem != "" {
		t.Fatal(problem)
	}
	if lines := got.Lines["calc/calc.toy"]; !maps.Equal(lines, map[int]bool{2: true}) {
		t.Errorf("lines: got %v, want map[2:true]", lines)
	}
	if g := got.Packages["calc"]; strings.Join(g.Funcs, ",") != "mul" || g.Whole {
		t.Errorf("got %+v, want mul", got.Packages)
	}
}

// A file as it is at HEAD changes no line.
func TestChangedLinesUnchanged(t *testing.T) {
	dir := committed(t, map[string]string{"calc/calc.go": "package calc\n"})

	changed, problem := ChangedLines(dir, Rev("HEAD"), "calc/calc.go", "package calc\n"), ""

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

	changed, problem := ChangedLines(dir, Rev("HEAD"), "calc/calc.go", "package calc\n\nvar x = 1\n"), ""

	if problem != "" || !changed[3] {
		t.Errorf("got %v, %q; want line 3 changed", changed, problem)
	}
}

// The changed lines need no git diff (#555): with a git whose diff fails,
// the added line still counts as changed.
func TestChangedLinesNeedNoGitDiff(t *testing.T) {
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

	changed, problem := ChangedLines(dir, Rev("HEAD"), "calc/calc.go", "package calc\n\nvar x = 1\n"), ""

	if problem != "" || !maps.Equal(changed, map[int]bool{2: true, 3: true}) {
		t.Errorf("got %v, %q; want lines 2 and 3 changed", changed, problem)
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
			return os.WriteFile(filepath.Join(dir, "calc", "calc.toy"), []byte("x=1\n"), 0o644)
		}, true, false},
		{"a test file changed", func(dir string) error {
			return os.WriteFile(filepath.Join(dir, "calc", "calc_test.toy"), []byte("y=1\n"), 0o644)
		}, true, false},
		{"a new file", func(dir string) error {
			return os.WriteFile(filepath.Join(dir, "calc", "mul.toy"), []byte(": mul\n"), 0o644)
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
				dir = committed(t, map[string]string{".gitignore": "*.log\n", "README.md": "# calc\n", "calc/calc.toy": ": calc\n", "calc/calc_test.toy": ": calc\n", "notes/.keep": ""})
			}
			if err := c.change(dir); err != nil {
				t.Fatal(err)
			}
			t.Chdir(t.TempDir())

			if got := CodeClean(toy.Toy{}, dir, "HEAD"); got != c.want {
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
		"calc/calc.toy": ": calc\n", "calc/calc_test.toy": ": calc\n", "calc/sub.toy": ": calc\n",
	})
	for name, content := range map[string]string{
		"calc/calc_test.toy": "y=1\n",
		"calc/sub.toy":       "z=1\n",
		"calc/mul.toy":       ": mul\n",
		"calc/notes.txt":     "x",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	got := ChangedProduction(toy.Toy{}, dir, Rev("HEAD"), "calc/calc.toy", "x=1\n")

	want := map[string]string{
		"calc/calc.toy": "x=1\n",
		"calc/sub.toy":  "z=1\n",
		"calc/mul.toy":  ": mul\n",
	}
	if !maps.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
