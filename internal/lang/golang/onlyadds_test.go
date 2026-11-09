package golang

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

// Next to the tests, an edit may change or remove helpers (their lines in
// the old file) and add declarations no old test can use (#298). Anything
// else is another change: what runs before the tests, how the file builds, a
// predeclared name shadowed, an old type given a method, a test that is no
// Test function (Example, Fuzz).
func TestNonTestChanges(t *testing.T) {
	const old = `package calc

import "testing"

// helper is shared.
func helper() int {
	return 1
}

type box struct{ n int }

func (b box) get() int { return b.n }

// TestA uses helper.
func TestA(t *testing.T) { _ = helper() }
`
	edit := func(from, to string) string { return strings.Replace(old, from, to, 1) }
	imports := func(specs string) string { return edit(`import "testing"`, "import (\n"+specs+"\t\"testing\"\n)") }
	const (
		main    = old + "\nfunc TestMain(m *testing.M) { m.Run() }\n"
		initial = old + "\nfunc init() { _ = 1 }\n"
		example = old + "\nfunc ExampleHelper() {\n\tprintln(helper())\n\t// Output: 1\n}\n"
		fuzz    = old + "\nfunc FuzzHelper(f *testing.F) {\n\tf.Add(1)\n\tf.Fuzz(func(t *testing.T, n int) {})\n}\n"
	)
	for _, c := range []struct {
		name, old, new string
		helpers        []int
		other          bool
	}{
		{"same", old, old, nil, false},
		{"a test changed", old, edit("{ _ = helper() }", "{ _ = box{} }"), nil, false},
		{"a test's doc changed", old, edit("TestA uses helper", "TestA uses the helper"), nil, false},
		{"a test added", old, old + "func TestB(t *testing.T) {}\n", nil, false},
		{"function added", old, old + "func other() int { return 2 }\n", nil, false},
		{"type and its method added", old, old + "type pair struct{}\n\nfunc (pair) n() int { return 2 }\n", nil, false},
		{"pointer method on an added type", old, old + "type pair struct{}\n\nfunc (*pair) n() int { return 2 }\n", nil, false},
		{"const added", old, old + "const two = 2\n", nil, false},
		{"import added to the block", old, imports("\t\"strings\"\n") + "func up(s string) string { return strings.ToUpper(s) }\n", nil, false},
		{"named import added", old, imports("\tstr \"strings\"\n") + "func up(s string) string { return str.ToUpper(s) }\n", nil, false},
		{"function with a doc and a directive added", old, old + "// other is new.\n//go:noinline\nfunc other() int { return 2 }\n", nil, false},
		{"helpers reordered", old, strings.Replace(edit("type box struct{ n int }\n\n", ""), "// helper is shared.", "type box struct{ n int }\n\n// helper is shared.", 1), nil, false},
		{"helper changed", old, edit("return 1", "return 2"), []int{6, 7, 8}, false},
		{"helper's comment changed", old, edit("helper is shared", "helper is common"), []int{6, 7, 8}, false},
		{"helper removed", old, edit("// helper is shared.\nfunc helper() int {\n\treturn 1\n}\n", ""), []int{6, 7, 8}, false},
		{"helper changed and one added", old, edit("return 1", "return 2") + "func other() int { return 2 }\n", []int{6, 7, 8}, false},
		{"method changed", old, edit("return b.n", "return b.n + 1"), []int{12}, false},
		{"method on an old type", old, old + "func (box) m() int { return 2 }\n", nil, true},
		{"helper changed and an old type given a method of its name", old, edit("return 1", "return 2") + "func (box) helper() int { return 3 }\n", nil, true},
		{"method on an added generic type (not told apart)", old, old + "type pair[T any] struct{}\n\nfunc (pair[T]) n() int { return 2 }\n", nil, true},
		{"var added", old, old + "var seed = 2\n", nil, true},
		{"init added", old, initial, nil, true},
		{"init changed", initial, strings.Replace(initial, "_ = 1", "_ = 2", 1), nil, true},
		{"TestMain added", old, main, nil, true},
		{"TestMain changed", main, strings.Replace(main, "m.Run()", "_ = m.Run()", 1), nil, true},
		{"an example's output changed", example, strings.Replace(example, "Output: 1", "Output: 2", 1), nil, true},
		{"a fuzz test's seed changed", fuzz, strings.Replace(fuzz, "f.Add(1)", "f.Add(2)", 1), nil, true},
		{"type changed", old, edit("struct{ n int }", "struct{ n, m int }"), nil, true},
		{"blank import", old, imports("\t_ \"embed\"\n"), nil, true},
		{"dot import", old, imports("\t. \"strings\"\n"), nil, true},
		{"import alias changed", old, edit(`import "testing"`, `import tt "testing"`), nil, true},
		{"build constraint", old, "//go:build linux\n\n" + old, nil, true},
		{"function shadows a predeclared one", old, old + "func len(s string) int { return 0 }\n", nil, true},
		{"type shadows a predeclared one", old, old + "type error struct{}\n", nil, true},
		{"const shadows a predeclared one", old, old + "const true = false\n", nil, true},
		{"type added to a group", old, edit("type box struct{ n int }", "type (\n\tbox struct{ n int }\n\tpair struct{}\n)"), nil, true},
		{"other package", old, edit("package calc\n", "package calc_test\n"), nil, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			helpers, other, err := Go{}.NonTestChanges([]byte(c.old), []byte(c.new))
			got := slices.Sorted(maps.Keys(helpers))
			if err != nil || other != c.other || !slices.Equal(got, c.helpers) {
				t.Errorf("NonTestChanges = helpers %v, other %v, %v; want helpers %v, other %v", got, other, err, c.helpers, c.other)
			}
		})
	}
}

// A version that doesn't parse is an error, before or after the edit.
func TestNonTestChangesParseError(t *testing.T) {
	const ok, broken = "package calc\n", "package calc\nfunc {\n"
	for _, c := range [][2]string{{broken, ok}, {ok, broken}} {
		if helpers, other, err := (Go{}).NonTestChanges([]byte(c[0]), []byte(c[1])); err == nil || helpers != nil || other {
			t.Errorf("NonTestChanges(%q, %q) = %v, %v, %v; want an error", c[0], c[1], helpers, other, err)
		}
	}
}
