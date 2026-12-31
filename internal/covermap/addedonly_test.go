package covermap

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A file only adds when it keeps each declaration, each copy counted, and
// what is new in it is addable: an import of a used path, a method on a
// type that is new too (Q95).
func TestAddedOnly(t *testing.T) {
	add := lang.Decl{Kind: "func", Lines: [2]int{3, 5}, Source: "func Add", Func: "Add"}
	moved := add
	moved.Lines = [2]int{13, 15}
	helper := lang.Decl{Source: "func helper", Addable: true}
	hook := lang.Decl{Source: "func init"}
	strs := lang.Decl{Source: `"strings"`, Addable: true, Import: "strings"}
	typ := lang.Decl{Source: "type T int", Addable: true, Type: "T"}
	method := lang.Decl{Source: "func (T) M", Addable: true, Receiver: "T"}
	used := map[string]bool{"strings": true}
	for _, tc := range []struct {
		name    string
		was, is []lang.Decl
		fresh   bool
		used    map[string]bool
		want    bool
	}{
		{"the same declarations", []lang.Decl{add}, []lang.Decl{add}, false, nil, true},
		{"a moved declaration", []lang.Decl{add}, []lang.Decl{moved}, false, nil, true},
		{"an addable one is new", []lang.Decl{add}, []lang.Decl{add, helper}, false, nil, true},
		{"one that is not addable is new", []lang.Decl{add}, []lang.Decl{add, hook}, false, nil, false},
		{"one is gone", []lang.Decl{add, helper}, []lang.Decl{add}, false, nil, false},
		{"one of two copies is gone", []lang.Decl{helper, helper}, []lang.Decl{helper}, false, nil, false},
		{"a second copy that is not addable", []lang.Decl{hook}, []lang.Decl{hook, hook}, false, nil, false},
		{"an import of a used path", []lang.Decl{add}, []lang.Decl{add, strs}, false, used, true},
		{"an import of a new path", []lang.Decl{add}, []lang.Decl{add, strs}, false, nil, false},
		{"a new type", []lang.Decl{add}, []lang.Decl{add, typ}, false, nil, true},
		{"an addable one in an empty file", []lang.Decl{}, []lang.Decl{helper}, false, nil, true},
		{"a new file that is empty", nil, []lang.Decl{}, true, nil, true},
		{"a method on a new type", []lang.Decl{add}, []lang.Decl{add, method, typ}, false, nil, true},
		{"a method on an old type", []lang.Decl{typ}, []lang.Decl{typ, method}, false, nil, false},
		{"a new file", nil, []lang.Decl{helper}, true, nil, true},
		{"an old file without known declarations", nil, []lang.Decl{helper}, false, nil, false},
		{"a new file without known declarations", nil, nil, true, nil, false},
		{"declarations that are not known any more", []lang.Decl{add}, nil, false, nil, false},
	} {
		if got := AddedOnly(tc.was, tc.is, tc.fresh, tc.used); got != tc.want {
			t.Errorf("%s: AddedOnly = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// A new file only adds by the same rule, with nothing before it (#165).
func TestNewOnlyAdds(t *testing.T) {
	strs := lang.Decl{Source: `"strings"`, Addable: true, Import: "strings"}
	if !NewOnlyAdds([]lang.Decl{strs}, map[string]bool{"strings": true}) {
		t.Error("an import of a used path: got false, want true")
	}
	if NewOnlyAdds([]lang.Decl{strs}, nil) {
		t.Error("an import of a new path: got true, want false")
	}
}
