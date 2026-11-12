package golang

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

const shapeSrc = `package calc

import "strings"

//go:embed data.txt
var data string

func init() { data = strings.TrimSpace(data) }

func init() {}

// Join joins.
func Join(a []string) string {
	return strings.Join(a, ",")
}

type C struct{}

func (*C) Sub(a, b int) int {
	return a - b
}

type L[T any] []T

func (l L[T]) Len() int { return len(l) }
`

func shape(t *testing.T, src string) lang.Shape {
	t.Helper()
	s, err := Go{}.Shape([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestShapeFuncs(t *testing.T) {
	got := shape(t, shapeSrc).Funcs
	// Methods and inits may run with no call that names them: Implicit.
	want := map[string]lang.Func{"init#0": {From: 8, To: 8, Implicit: true}, "init#1": {From: 10, To: 10, Implicit: true}, "Join": {From: 13, To: 15}, "C.Sub": {From: 19, To: 21, Implicit: true}, "L.Len": {From: 25, To: 25, Implicit: true}}
	if len(got) != len(want) {
		t.Fatalf("funcs %v, want keys of %v", got, want)
	}
	for k, w := range want {
		f, ok := got[k]
		if !ok || f.From != w.From || f.To != w.To || f.Implicit != w.Implicit {
			t.Errorf("%s: got %+v (found %v), want lines %d-%d, implicit %v", k, f, ok, w.From, w.To, w.Implicit)
		}
	}
}

// Imports have their own hash: whether an import change loads new code is
// the dependency tree's question, not the skeleton's (Q66).
func TestShapeImports(t *testing.T) {
	base := shape(t, shapeSrc)
	if got := shape(t, strings.Replace(shapeSrc, `import "strings"`, "import \"strings\"\nimport _ \"fmt\"", 1)); got.Imports == base.Imports {
		t.Error("an added import left Imports unchanged")
	}
	if got := shape(t, strings.Replace(shapeSrc, "a - b", "b - a", 1)); got.Imports != base.Imports {
		t.Error("a body change changed Imports")
	}
}

func TestShapeCompare(t *testing.T) {
	base := shape(t, shapeSrc)
	for _, c := range []struct {
		name, old, new string
		skeleton       bool     // skeleton changes
		bodies         []string // funcs whose body changes
	}{
		{"body", "a - b", "b - a", false, []string{"C.Sub"}},
		{"body formatting", "return a - b", "return a -   b // c", false, nil},
		{"line shift", "type C struct{}", "type C struct{}\n\n", false, nil},
		{"doc comment", "// Join joins.", "// Join joins two.", false, nil},
		{"doc paragraph", "// Join joins.", "// Join joins.\n//\n// More.", false, nil},
		{"body comment", "\treturn a - b", "\t// the difference\n\treturn a - b", false, nil},
		// Comments Go acts on are code (Q85): +build, //line and cgo's //export.
		{"plus build", "package calc", "// +build linux\n\npackage calc", true, nil},
		{"line directive", "\treturn a - b", "//line other.go:1\n\treturn a - b", true, nil},
		{"cgo export", "// Join joins.", "// Join joins.\n//export Join", true, nil},
		{"signature", "Sub(a, b int) int", "Sub(a, b int64) int", false, []string{"C.Sub"}},
		{"directive", "//go:embed data.txt", "//go:embed other.txt", true, nil},
		{"var", "var data string", "var data = \"x\"", true, nil},
		{"var comment", "var data string", "var data string // the data", false, nil},
		{"import", `import "strings"`, "import \"strings\"\nimport _ \"fmt\"", false, nil}, // in Imports (Q66)
	} {
		t.Run(c.name, func(t *testing.T) {
			if !strings.Contains(shapeSrc, c.old) {
				t.Fatalf("%q not in source", c.old)
			}
			got := shape(t, strings.Replace(shapeSrc, c.old, c.new, 1))
			if (got.Skeleton != base.Skeleton) != c.skeleton {
				t.Errorf("skeleton changed: %v, want %v", got.Skeleton != base.Skeleton, c.skeleton)
			}
			for k, f := range base.Funcs {
				changed := got.Funcs[k].Body != f.Body
				want := false
				for _, b := range c.bodies {
					want = want || b == k
				}
				if changed != want {
					t.Errorf("%s body changed: %v, want %v", k, changed, want)
				}
			}
		})
	}
}

// The skeleton holds the package clause and every //go: directive, also one
// that is no declaration's doc comment, like a build constraint.
func TestShapeSkeletonPackageAndBuildConstraint(t *testing.T) {
	base := shape(t, "//go:build linux\n\n"+shapeSrc)
	for _, c := range []struct{ name, src string }{
		{"package", "//go:build linux\n\n" + strings.Replace(shapeSrc, "package calc", "package calc2", 1)},
		{"build constraint", "//go:build darwin\n\n" + shapeSrc},
	} {
		if got := shape(t, c.src); got.Skeleton == base.Skeleton {
			t.Errorf("%s change left the skeleton unchanged", c.name)
		}
	}
}

// cgo's preamble, the comment before an import of "C", is C code (Q85):
// it counts in the imports, before a lone import and inside a group.
func TestShapeCgoPreamble(t *testing.T) {
	for _, form := range []string{
		"package p\n\n// #include <stdio.h>\nimport \"C\"\n",
		"package p\n\nimport (\n\t\"fmt\"\n\n\t// #include <stdio.h>\n\t\"C\"\n)\n\nvar _ = fmt.Sprint\n",
		"package p\n\n// The imports.\nimport (\n\t// #include <stdio.h>\n\t\"C\"\n)\n",
	} {
		was, is := shape(t, form), shape(t, strings.Replace(form, "stdio", "stdlib", 1))
		if was.Imports == is.Imports {
			t.Errorf("preamble changed, imports did not:\n%s", form)
		}
	}
	// A group's own doc comment is no preamble, even with "C" in it, nor is
	// the doc comment of another import.
	group := "package p\n\n// The imports.\nimport (\n\t// Sprint.\n\t\"fmt\"\n\t\"C\"\n)\n\nvar _ = fmt.Sprint\n"
	for old, new := range map[string]string{"The imports.": "Imports.", "Sprint.": "For Sprint."} {
		if was, is := shape(t, group), shape(t, strings.Replace(group, old, new, 1)); was.Imports != is.Imports {
			t.Errorf("comment %q changed the imports", old)
		}
	}
	shape(t, "package p\n\nimport \"C\"\n") // no preamble
}

// A call's spread (f(xs...)) and an alias (type T = U) live only in a
// position of the syntax tree, yet they change what the code does.
func TestShapeSpreadAndAlias(t *testing.T) {
	const call = "package p\n\nfunc F(xs ...any) {}\n\nfunc G(xs []any) { F(xs...) }\n"
	if was, is := shape(t, call), shape(t, strings.Replace(call, "F(xs...)", "F(xs)", 1)); was.Funcs["G"].Body == is.Funcs["G"].Body {
		t.Error("spread dropped, body unchanged")
	}
	const alias = "package p\n\nimport \"time\"\n\ntype T = time.Duration\n"
	if was, is := shape(t, alias), shape(t, strings.Replace(alias, "T = time", "T time", 1)); was.Skeleton == is.Skeleton {
		t.Error("alias made a defined type, skeleton unchanged")
	}
}

// An example's expected output is code (Q85): go test runs the example
// and compares, as go/doc reads it. Its other comments are not.
func TestShapeExampleOutput(t *testing.T) {
	const example = "package calc_test\n\nimport \"fmt\"\n\nfunc ExampleAdd() {\n\t// adds\n\tfmt.Println(5)\n\t// Output: 5\n}\n"
	base := shape(t, example).Funcs["ExampleAdd"].Body
	for _, c := range []struct {
		name, old, new string
		code           bool
	}{
		{"output", "// Output: 5", "// Output: 6", true},
		{"unordered", "// Output: 5", "// Unordered output: 5", true},
		{"no output, so not run", "\t// Output: 5\n", "", true},
		{"other comment", "// adds", "// prints the sum", false},
	} {
		if got := shape(t, strings.Replace(example, c.old, c.new, 1)).Funcs["ExampleAdd"].Body; (got != base) != c.code {
			t.Errorf("%s: body changed %v, want %v", c.name, got != base, c.code)
		}
	}
	empty := strings.Replace(example, "// Output: 5", "// Output:", 1)
	if shape(t, empty).Funcs["ExampleAdd"].Body == shape(t, strings.Replace(empty, "\t// Output:\n", "", 1)).Funcs["ExampleAdd"].Body {
		t.Error("an empty output runs the example, no output does not: want different bodies")
	}
}

// The go tool builds no file under a dir named testdata, nor one whose
// name, or a dir's, starts with _ or . (go help packages): such a file is
// data a test may read, comments included (Q85).
func TestUnbuilt(t *testing.T) {
	for path, want := range map[string]bool{
		"calc.go":             false,
		"sub/calc_test.go":    false,
		"testdata.go":         false,
		"testdata/src/a/a.go": true,
		"sub/testdata/x.go":   true,
		"_tools/gen.go":       true,
		".hidden/x.go":        true,
		"sub/_scratch.go":     true,
	} {
		if got := (Go{}).Unbuilt(path); got != want {
			t.Errorf("Unbuilt(%q) = %v, want %v", path, got, want)
		}
	}
}

// Source that does not parse has no shape.
func TestShapeBrokenSource(t *testing.T) {
	if _, err := (Go{}).Shape([]byte("package")); err == nil {
		t.Error("broken source: want an error")
	}
}
