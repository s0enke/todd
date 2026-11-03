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
		{"signature", "Sub(a, b int) int", "Sub(a, b int64) int", false, []string{"C.Sub"}},
		{"directive", "//go:embed data.txt", "//go:embed other.txt", true, nil},
		{"var", "var data string", "var data = \"x\"", true, nil},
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

// Source that does not parse has no shape.
func TestShapeBrokenSource(t *testing.T) {
	if _, err := (Go{}).Shape([]byte("package")); err == nil {
		t.Error("broken source: want an error")
	}
}
