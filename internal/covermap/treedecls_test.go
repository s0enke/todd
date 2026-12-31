package covermap

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A tree has a declaration by the key of its function or by one of its
// names, in a production file and in a test file.
func TestTreeDecls(t *testing.T) {
	add := lang.Decl{Source: "func Add", Func: "Add"}
	consts := lang.Decl{Source: "const One, Two = 1, 2", Names: "One Two"}
	want := lang.Decl{Source: "var want = 1", Names: "want"}
	tree := Tree{
		Decls:  map[string][]lang.Decl{"calc.toy": {add, consts}},
		Shapes: map[string]lang.Shape{"shape.toy": {Funcs: map[string]lang.Func{"Sub": {}}}},
		Tests:  map[string]TestFile{"calc_test.toy": {Tests: map[string]string{"TestAdd": "t1"}, Decls: []lang.Decl{want}}},
	}
	for _, tc := range []struct {
		name, file, key string
		decls           []lang.Decl
		declares        bool
	}{
		{"a function", "calc.toy", "Add", []lang.Decl{add}, true},
		{"the first name", "calc.toy", "One", []lang.Decl{consts}, true},
		{"the second name", "calc.toy", "Two", []lang.Decl{consts}, true},
		{"a part of a name", "calc.toy", "Tw", nil, false},
		{"a name in a test file", "calc_test.toy", "want", []lang.Decl{want}, true},
		{"a function of the shape alone", "shape.toy", "Sub", nil, true},
		{"a test", "calc_test.toy", "TestAdd", nil, true},
		{"a name of another file", "shape.toy", "Add", nil, false},
	} {
		if got := tree.DeclsOf(tc.file, tc.key); !slices.Equal(got, tc.decls) {
			t.Errorf("%s: DeclsOf = %v, want %v", tc.name, got, tc.decls)
		}
		if got := tree.Declares(tc.file, tc.key); got != tc.declares {
			t.Errorf("%s: Declares = %v, want %v", tc.name, got, tc.declares)
		}
	}
}

// A declaration moved to the files of the same dir that have it now, at
// whatever lines; another source under its key, and another dir, are none.
func TestTreeMovedTo(t *testing.T) {
	add := lang.Decl{Source: "func Add", Func: "Add", Lines: [2]int{3, 5}}
	moved := add
	moved.Lines = [2]int{13, 15}
	changed := add
	changed.Source = "func Add changed"
	was := Tree{Decls: map[string][]lang.Decl{"calc/calc.toy": {add}}}
	now := Tree{
		Files: map[string]string{"calc/b.toy": "h", "calc/a.toy": "h", "calc/changed.toy": "h", "other/a.toy": "h"},
		Decls: map[string][]lang.Decl{
			"calc/b.toy": {moved}, "calc/a.toy": {moved}, "calc/changed.toy": {changed}, "other/a.toy": {moved},
		},
	}
	if got, want := now.MovedTo(was, "calc/calc.toy", "Add"), []string{"calc/a.toy", "calc/b.toy"}; !slices.Equal(got, want) {
		t.Errorf("MovedTo(Add) = %v, want %v", got, want)
	}
	if got := now.MovedTo(was, "calc/calc.toy", "Sub"); len(got) != 0 {
		t.Errorf("MovedTo(Sub) = %v, want none", got)
	}
}

// The identity of a declaration leaves out its kind, its lines and its
// names, and keeps all else.
func TestDeclIdentity(t *testing.T) {
	d := lang.Decl{ // each field set, whether they fit together or not
		Kind: "type", Lines: [2]int{3, 5}, Names: "T",
		Source: "type T int", Removable: true, Addable: true, Import: "strings", Receiver: "R", Type: "T", Func: "F",
	}
	want := lang.Decl{Source: "type T int", Removable: true, Addable: true, Import: "strings", Receiver: "R", Type: "T", Func: "F"}
	if got := DeclIdentity(d); got != want {
		t.Errorf("DeclIdentity = %+v, want %+v", got, want)
	}
}
