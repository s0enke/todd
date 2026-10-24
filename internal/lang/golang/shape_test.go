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
	want := map[string][2]int{"init#0": {8, 8}, "init#1": {10, 10}, "Join": {13, 15}, "C.Sub": {19, 21}, "L.Len": {25, 25}}
	if len(got) != len(want) {
		t.Fatalf("funcs %v, want keys of %v", got, want)
	}
	for k, lines := range want {
		f, ok := got[k]
		if !ok || f.From != lines[0] || f.To != lines[1] {
			t.Errorf("%s: got %+v (found %v), want lines %v", k, f, ok, lines)
		}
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
		{"signature", "Sub(a, b int) int", "Sub(a, b int64) int", true, nil},
		{"directive", "//go:embed data.txt", "//go:embed other.txt", true, nil},
		{"var", "var data string", "var data = \"x\"", true, nil},
		{"import", `import "strings"`, "import \"strings\"\nimport _ \"fmt\"", true, nil},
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
