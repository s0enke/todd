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
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := committed(t, map[string]string{"go.mod": "module calc\n", "calc/calc.go": calc})

			got, problem := ScopeOf(golang.Go{}, dir, c.file, c.content)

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

			got, problem := ScopeOf(golang.Go{}, dir, "calc/calc.go", c.calc)

			if problem != "" {
				t.Fatal(problem)
			}
			if g := got.Packages["calc"]; g.Whole != c.want.Whole || strings.Join(g.Funcs, ",") != strings.Join(c.want.Funcs, ",") {
				t.Errorf("got %+v, want %+v", g, c.want)
			}
		})
	}
}

// A diff todd cannot make is a problem, not an empty scope.
func TestScopeOfProblem(t *testing.T) {
	dir := committed(t, map[string]string{"go.mod": "module calc\n", "calc/calc.go": "package calc\n"})
	t.Setenv("TMPDIR", filepath.Join(dir, "missing"))

	if _, problem := ScopeOf(golang.Go{}, dir, "calc/calc.go", "package calc\n\nvar x = 1\n"); problem == "" {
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
