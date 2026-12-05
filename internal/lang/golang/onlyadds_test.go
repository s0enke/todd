package golang

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

// Next to the tests, an edit may change or remove helpers (their lines in
// the old file), types and consts (their names), give an old type a method
// (the type's name, #1053), drop imports only removed tests used (#484), and
// add declarations no old test can use (#298). Anything else is another
// change: what runs before the tests, how the file builds, a predeclared
// name shadowed, a test that is no Test function (Example, Fuzz).
func TestTestFileEdit(t *testing.T) {
	const old = `package calc

import "testing"

// helper is shared.
func helper() int {
	return 1
}

type box struct{ n int }

func (b box) get() int { return b.n }

const unit = 1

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
		group   = old + "\nconst (\n\tlow = iota\n\thigh\n)\n"
		seeded  = old + "\nvar seed = 1\n"
	)
	for _, c := range []struct {
		name, old, new string
		helpers        []int
		decls          []string
		other          bool
	}{
		{"same", old, old, nil, nil, false},
		{"a test changed", old, edit("{ _ = helper() }", "{ _ = box{} }"), nil, nil, false},
		{"a test's doc changed", old, edit("TestA uses helper", "TestA uses the helper"), nil, nil, false},
		{"a test added", old, old + "func TestB(t *testing.T) {}\n", nil, nil, false},
		{"function added", old, old + "func other() int { return 2 }\n", nil, nil, false},
		{"type and its method added", old, old + "type pair struct{}\n\nfunc (pair) n() int { return 2 }\n", nil, nil, false},
		{"pointer method on an added type", old, old + "type pair struct{}\n\nfunc (*pair) n() int { return 2 }\n", nil, nil, false},
		{"const added", old, old + "const two = 2\n", nil, nil, false},
		{"import added to the block", old, imports("\t\"strings\"\n") + "func up(s string) string { return strings.ToUpper(s) }\n", nil, nil, false},
		{"named import added", old, imports("\tstr \"strings\"\n") + "func up(s string) string { return str.ToUpper(s) }\n", nil, nil, false},
		{"function with a doc and a directive added", old, old + "// other is new.\n//go:noinline\nfunc other() int { return 2 }\n", nil, nil, false},
		{"helpers reordered", old, strings.Replace(edit("type box struct{ n int }\n\n", ""), "// helper is shared.", "type box struct{ n int }\n\n// helper is shared.", 1), nil, nil, false},
		{"helper changed", old, edit("return 1", "return 2"), []int{6, 7, 8}, nil, false},
		{"helper's comment changed", old, edit("helper is shared", "helper is common"), []int{6, 7, 8}, nil, false},
		{"helper removed", old, edit("// helper is shared.\nfunc helper() int {\n\treturn 1\n}\n", ""), []int{6, 7, 8}, nil, false},
		{"helper changed and one added", old, edit("return 1", "return 2") + "func other() int { return 2 }\n", []int{6, 7, 8}, nil, false},
		{"method changed", old, edit("return b.n", "return b.n + 1"), []int{12}, nil, false},
		{"type changed", old, edit("struct{ n int }", "struct{ n, m int }"), nil, []string{"box"}, false},
		{"type's doc added", old, edit("type box", "// box holds n.\ntype box"), nil, []string{"box"}, false},
		{"type removed", old, edit("type box struct{ n int }\n\n", ""), nil, []string{"box"}, false},
		{"type added to a group", old, edit("type box struct{ n int }", "type (\n\tbox struct{ n int }\n\tpair struct{}\n)"), nil, []string{"box"}, false},
		{"const changed", old, edit("unit = 1", "unit = 2"), nil, []string{"unit"}, false},
		{"const group changed", group, strings.Replace(group, "\thigh\n", "\tmid\n\thigh\n", 1), nil, []string{"high", "low"}, false},
		{"helper and type changed", old, strings.Replace(edit("return 1", "return 2"), "struct{ n int }", "struct{ n, m int }", 1), []int{6, 7, 8}, []string{"box"}, false},
		{"method on an old type", old, old + "func (box) m() int { return 2 }\n", nil, []string{"box"}, false},
		{"pointer method on an old type", old, old + "func (*box) m() int { return 2 }\n", nil, []string{"box"}, false},
		{"method through an alias of an old type", old, old + "type Alias = box\n\nfunc (Alias) m() int { return 2 }\n", nil, []string{"box"}, false},
		{"helper changed and an old type given a method of its name", old, edit("return 1", "return 2") + "func (box) helper() int { return 3 }\n", []int{6, 7, 8}, []string{"box"}, false},
		{"method on an added generic type (not told apart)", old, old + "type pair[T any] struct{}\n\nfunc (pair[T]) n() int { return 2 }\n", nil, nil, true},
		{"method on a defined type of an old one", old, old + "type local box\n\nfunc (local) m() int { return 2 }\n", nil, nil, false}, // local is new, not an alias of box
		{"var added", old, seeded, nil, nil, false}, // call-free: an addition (#985)
		{"var changed", seeded, strings.Replace(seeded, "seed = 1", "seed = 2", 1), nil, nil, true},
		{"var removed", seeded, old, nil, nil, true},
		{"init added", old, initial, nil, nil, true},
		{"init changed", initial, strings.Replace(initial, "_ = 1", "_ = 2", 1), nil, nil, true},
		{"TestMain added", old, main, nil, nil, true},
		{"TestMain changed", main, strings.Replace(main, "m.Run()", "_ = m.Run()", 1), nil, nil, true},
		{"an example's output changed", example, strings.Replace(example, "Output: 1", "Output: 2", 1), nil, nil, true},
		{"a fuzz test's seed changed", fuzz, strings.Replace(fuzz, "f.Add(1)", "f.Add(2)", 1), nil, nil, true},
		{"import removed with its test", imports("\t\"strings\"\n") + "func TestB(t *testing.T) { _ = strings.ToUpper(\"\") }\n", old, nil, nil, false},
		{"named import removed with its test", imports("\tstr \"strings\"\n") + "func TestB(t *testing.T) { _ = str.ToUpper(\"\") }\n", old, nil, nil, false},
		{"blank import", old, imports("\t_ \"embed\"\n"), nil, nil, true},
		{"blank import removed", imports("\t_ \"embed\"\n"), old, nil, nil, true},
		{"dot import", old, imports("\t. \"strings\"\n"), nil, nil, true},
		{"dot import removed with its test", imports("\t. \"strings\"\n") + "func TestB(t *testing.T) { _ = ToUpper(\"\") }\n", old, nil, nil, true},
		{"import alias changed", old, edit(`import "testing"`, `import tt "testing"`), nil, nil, true},
		{"build constraint", old, "//go:build linux\n\n" + old, nil, nil, true},
		{"function shadows a predeclared one", old, old + "func len(s string) int { return 0 }\n", nil, nil, true},
		{"type shadows a predeclared one", old, old + "type error struct{}\n", nil, nil, true},
		{"const shadows a predeclared one", old, old + "const true = false\n", nil, nil, true},
		{"other package", old, edit("package calc\n", "package calc_test\n"), nil, nil, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			e, err := Go{}.TestFileEdit([]byte(c.old), []byte(c.new))
			helpers := slices.Sorted(maps.Keys(e.Helpers))
			if err != nil || e.Other != c.other || !slices.Equal(helpers, c.helpers) || !slices.Equal(e.Decls, c.decls) {
				t.Errorf("TestFileEdit = %+v (helpers %v), %v; want helpers %v, decls %v, other %v", e, helpers, err, c.helpers, c.decls, c.other)
			}
		})
	}
}

// A version that doesn't parse is an error, before or after the edit.
func TestTestFileEditParseError(t *testing.T) {
	const ok, broken = "package calc\n", "package calc\nfunc {\n"
	for _, c := range [][2]string{{broken, ok}, {ok, broken}} {
		if e, err := (Go{}).TestFileEdit([]byte(c[0]), []byte(c[1])); err == nil || e.Other || e.Helpers != nil {
			t.Errorf("TestFileEdit(%q, %q) = %+v, %v; want an error", c[0], c[1], e, err)
		}
	}
}
