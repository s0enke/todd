package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// module writes files into a new module dir and returns it.
func module(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		if err := os.MkdirAll(filepath.Join(dir, filepath.Dir(name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

const gomod = "module example.com/s\n\ngo 1.24\n"

const shapes = `package shapes

type Point struct{ X, Y int }
type Box struct{ Min, Max Point }
type Hidden struct{ N int }
type Node struct{ Next *Node }

func describe(v any) string { return "" }

func Show(p Point) string {
	return describe(p)
}

func Any(p *Point) any {
	v := any(p)
	return v
}

func ShowBox(b Box) string {
	return describe(b)
}

func Sum(h Hidden) int { return h.N }

func Twice(p Point) string { return describe(p) + describe(&p) }

func Index(m map[Point]bool) string { return describe(m) }

func ShowNode(n Node) string { return describe(n) }

func Wrap[T any](v T) string { return describe(v) }

func ShowWrapped(p Point) string { return Wrap(p) }

func Lookup(m map[string]Point) string { return describe(m) }

func Pick(p Point, c bool) any {
	var v any
	if c {
		v = p
	}
	return v
}
`

const shapesTest = `package shapes

import "testing"

func TestShow(t *testing.T) { describe(Point{}) }
`

// For each asked line of a type declaration, the helper answers the lines
// where a value of a type containing that type becomes an interface (Q115,
// #1443), each once and in order: an implicit conversion (a call argument)
// at its call, an explicit one at itself, one through a pointer, a map's
// key or value, a generic function or a struct that holds the type as a
// field, and
// one in a test file; a type that never converts has none, and so has a
// line of no type.
func TestConversions(t *testing.T) {
	root := module(t, map[string]string{"go.mod": gomod, "shapes/shapes.go": shapes, "shapes/shapes_test.go": shapesTest})
	for _, c := range []struct {
		name  string
		asked []line
		want  []line
	}{
		{"a converted type", []line{{"shapes/shapes.go", 3}}, []line{{"shapes/shapes.go", 11}, {"shapes/shapes.go", 15}, {"shapes/shapes.go", 20}, {"shapes/shapes.go", 25}, {"shapes/shapes.go", 27}, {"shapes/shapes.go", 31}, {"shapes/shapes.go", 35}, {"shapes/shapes.go", 38}, {"shapes/shapes_test.go", 5}}},
		{"a type that holds it", []line{{"shapes/shapes.go", 4}}, []line{{"shapes/shapes.go", 20}}},
		{"a type that never converts", []line{{"shapes/shapes.go", 5}}, nil},
		{"a line of no type", []line{{"shapes/shapes.go", 8}}, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := conversions(root, c.asked)

			if err != nil || !slices.Equal(got, c.want) {
				t.Errorf("got %v (%v), want %v", got, err, c.want)
			}
		})
	}
}

// A module that does not load or type-check gets no answer: its
// conversions are unknown, and todd keeps the package mark. So does one
// that converts the type outside any function body (a var initializer):
// no line of a test's coverage stands for that.
func TestConversionsWithoutAnswer(t *testing.T) {
	for _, c := range []struct {
		name  string
		files map[string]string
		sub   string
	}{
		{"a type error", map[string]string{"go.mod": gomod, "shapes/shapes.go": "package shapes\n\ntype Point struct{ X int }\n\nfunc F() any { return Point{X: \"x\"} }\n"}, ""},
		{"no module", map[string]string{"shapes/shapes.go": "package shapes\n\ntype Point struct{ X int }\n"}, ""},
		{"no dir", map[string]string{"go.mod": gomod}, "gone"},
		{"a var initializer", map[string]string{"go.mod": gomod, "shapes/shapes.go": "package shapes\n\ntype Point struct{ X int }\n\nvar Origin any = Point{}\n"}, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := filepath.Join(module(t, c.files), c.sub)

			if got, err := conversions(root, []line{{"shapes/shapes.go", 3}}); err == nil {
				t.Errorf("got %v, want an error", got)
			}
		})
	}
}

// The helper reads the asked lines from lines.json in the working dir,
// which todd writes into .todd-convert of the module root, and prints its
// answer as JSON; with no answer, nothing.
func TestMainPrintsAnswer(t *testing.T) {
	asked := `[{"File": "shapes/shapes.go", "Line": 4}]`
	for _, c := range []struct {
		name  string
		gomod string
		lines string
		want  string
	}{
		{"an answer", gomod, asked, `[{"File":"shapes/shapes.go","Line":20}]` + "\n"},
		{"no answer", "", asked, ""},
		{"no asked lines", gomod, "", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			files := map[string]string{"shapes/shapes.go": shapes}
			if c.gomod != "" {
				files["go.mod"] = c.gomod
			}
			if c.lines != "" {
				files[".todd-convert/lines.json"] = c.lines
			}
			dir := filepath.Join(module(t, files), ".todd-convert")
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			t.Chdir(dir)
			out, err := os.Create(filepath.Join(t.TempDir(), "stdout"))
			if err != nil {
				t.Fatal(err)
			}
			stdout := os.Stdout
			os.Stdout = out
			main()
			os.Stdout = stdout

			got, err := os.ReadFile(out.Name())
			if err != nil || string(got) != c.want {
				t.Errorf("printed %q (%v), want %q", got, err, c.want)
			}
		})
	}
}
