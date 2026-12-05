package golang

import (
	"slices"
	"strings"
	"testing"
)

// The edit's added declarations a test could name — added helper functions,
// types and consts — are reported in Added (#1052), so the check can tell an
// addition that nothing uses. A method on an added type rides along: it can
// be reached only through the type. Added is left empty when the edit also
// adds something that runs on its own — a var's initializer, or an Example or
// Fuzz go test runs — because that takes effect without a test naming it. A
// var, init and TestMain added alone are more than an add, so Other; a method
// on an old type is a changed declaration (#1053), reported in Decls.
func TestTestFileEditAdded(t *testing.T) {
	const old = `package calc

import "testing"

func helper() int { return 1 }

type box struct{ n int }

const unit = 1

func TestA(t *testing.T) { _ = helper() }
`
	for _, c := range []struct {
		name, new string
		added     []string
		other     bool
	}{
		{"nothing added", old, nil, false},
		{"a helper", old + "func other() int { return 2 }\n", []string{"other"}, false},
		{"a type", old + "type pair struct{}\n", []string{"pair"}, false},
		{"a const", old + "const two = 2\n", []string{"two"}, false},
		{"a const group", old + "const (\n\tlo = iota\n\thi\n)\n", []string{"hi", "lo"}, false},
		{"a type group", old + "type (\n\tpair struct{}\n\ttrio struct{}\n)\n", []string{"pair", "trio"}, false},
		{"a helper, a type and a const", old + "func other() int { return 2 }\n\ntype pair struct{}\n\nconst two = 2\n", []string{"other", "pair", "two"}, false},
		{"a type and its method", old + "type pair struct{}\n\nfunc (pair) n() int { return 2 }\n", []string{"pair"}, false},
		{"an alias of an old type and a method on it", old + "type Alias = box\n\nfunc (Alias) String() string { return \"\" }\n", nil, false},
		{"a helper changed and a type added", strings.Replace(old, "return 1", "return 2", 1) + "type pair struct{}\n", []string{"pair"}, false},
		{"an example", old + "func ExampleHelper() {\n\tprintln(helper())\n\t// Output: 1\n}\n", nil, false},
		{"a var", old + "var seed = 1\n", nil, false},
		{"a helper and a var", old + "func other() int { return 2 }\n\nvar seed = 1\n", nil, false},
		{"a helper and an example", old + "func other() int { return 2 }\n\nfunc ExampleHelper() {\n\tprintln(helper())\n\t// Output: 1\n}\n", nil, false},
		{"a helper and a fuzz", old + "func other() int { return 2 }\n\nfunc FuzzOther(f *testing.F) { f.Fuzz(func(t *testing.T, b []byte) {}) }\n", nil, false},
		{"init", old + "func init() { _ = 1 }\n", nil, true},
		{"TestMain", old + "func TestMain(m *testing.M) { m.Run() }\n", nil, true},
		{"a method on an old type", old + "func (box) m() int { return 2 }\n", nil, false}, // a changed decl (#1053), not Other
	} {
		t.Run(c.name, func(t *testing.T) {
			e, err := Go{}.TestFileEdit([]byte(old), []byte(c.new))
			if err != nil || e.Other != c.other || !slices.Equal(e.Added, c.added) {
				t.Errorf("TestFileEdit Added = %v, Other = %v, %v; want Added %v, Other %v", e.Added, e.Other, err, c.added, c.other)
			}
		})
	}
}
