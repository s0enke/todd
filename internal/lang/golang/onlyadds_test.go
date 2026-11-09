package golang

import (
	"strings"
	"testing"
)

// A test edit that keeps everything next to the tests and only adds
// declarations no old test can use changes no old test (#298). What runs
// before the tests, changes how the file builds, shadows a predeclared name
// or gives an old type a method is not such an addition.
func TestOnlyAdds(t *testing.T) {
	const old = `package calc

import "testing"

// helper is shared.
func helper() int { return 1 }

type box struct{ n int }

// TestA uses helper.
func TestA(t *testing.T) { _ = helper() }
`
	edit := func(from, to string) string { return strings.Replace(old, from, to, 1) }
	imports := func(specs string) string { return edit(`import "testing"`, "import (\n"+specs+"\t\"testing\"\n)") }
	for _, c := range []struct {
		name, new string
		want      bool
	}{
		{"same", old, true},
		{"a test changed", edit("{ _ = helper() }", "{ _ = box{} }"), true},
		{"a test's doc changed", edit("TestA uses helper", "TestA uses the helper"), true},
		{"a test added", old + "func TestB(t *testing.T) {}\n", true},
		{"function added", old + "func other() int { return 2 }\n", true},
		{"type and its method added", old + "type pair struct{}\n\nfunc (pair) n() int { return 2 }\n", true},
		{"pointer method on an added type", old + "type pair struct{}\n\nfunc (*pair) n() int { return 2 }\n", true},
		{"const added", old + "const two = 2\n", true},
		{"import added to the block", imports("\t\"strings\"\n") + "func up(s string) string { return strings.ToUpper(s) }\n", true},
		{"named import added", imports("\tstr \"strings\"\n") + "func up(s string) string { return str.ToUpper(s) }\n", true},
		{"comment added", old + "// other is new.\nfunc other() int { return 2 }\n", true},
		{"helpers reordered", strings.Replace(edit("type box struct{ n int }\n\n", ""), "// helper is shared.", "type box struct{ n int }\n\n// helper is shared.", 1), true},
		{"helper changed", edit("return 1", "return 2"), false},
		{"helper removed", edit("func helper() int { return 1 }\n", ""), false},
		{"comment changed", edit("helper is shared", "helper is common"), false},
		{"method on an old type", old + "func (box) m() int { return 2 }\n", false},
		{"method on an added generic type (not told apart)", old + "type pair[T any] struct{}\n\nfunc (pair[T]) n() int { return 2 }\n", false},
		{"var added", old + "var seed = 2\n", false},
		{"init added", old + "func init() {}\n", false},
		{"TestMain added", old + "func TestMain(m *testing.M) { m.Run() }\n", false},
		{"blank import", imports("\t_ \"embed\"\n"), false},
		{"dot import", imports("\t. \"strings\"\n"), false},
		{"import alias changed", edit(`import "testing"`, `import tt "testing"`), false},
		{"build constraint", "//go:build linux\n\n" + old, false},
		{"directive", old + "//go:noinline\nfunc other() int { return 2 }\n", false},
		{"function shadows a predeclared one", old + "func len(s string) int { return 0 }\n", false},
		{"type shadows a predeclared one", old + "type error struct{}\n", false},
		{"const shadows a predeclared one", old + "const true = false\n", false},
		{"type added to a group", edit("type box struct{ n int }", "type (\n\tbox struct{ n int }\n\tpair struct{}\n)"), false},
		{"other package", edit("package calc\n", "package calc_test\n"), false},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := Go{}.OnlyAdds([]byte(old), []byte(c.new))
			if err != nil || got != c.want {
				t.Errorf("OnlyAdds = %v, %v; want %v", got, err, c.want)
			}
		})
	}
}

// A version that doesn't parse is an error, before or after the edit.
func TestOnlyAddsParseError(t *testing.T) {
	const ok, broken = "package calc\n", "package calc\nfunc {\n"
	for _, c := range [][2]string{{broken, ok}, {ok, broken}} {
		if got, err := (Go{}).OnlyAdds([]byte(c[0]), []byte(c[1])); err == nil || got {
			t.Errorf("OnlyAdds(%q, %q) = %v, %v; want an error", c[0], c[1], got, err)
		}
	}
}
