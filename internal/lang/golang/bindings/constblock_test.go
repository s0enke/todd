package main

import (
	"reflect"
	"testing"
)

// Each constant has the bindings of its whole declaration, also one with an
// expression of its own: which expression a constant repeats is a rule of Go,
// and the helper holds no copy of it (#2231). A variable and a type have those
// of their own spec.
func TestBindingsOfAConstantAreThoseOfItsDeclaration(t *testing.T) {
	root := module(t, map[string]string{
		"go.mod":       gomod,
		"good/good.go": good,
		"a/a.go":       "package a\n\nimport x \"m/good\"\n\nconst (\n\tA = 1\n\tB = x.K\n\tC = 2\n)\n\nconst D = 3\n",
		"b/b.go":       "package b\n\nimport x \"m/good\"\n\nvar (\n\tA = 1\n\tB = x.V\n)\n\ntype (\n\tC int\n\tD x.T\n)\n",
	})

	found, err := bindings(root)

	got := texts(found)
	k := from("m/good", "x.K")
	want := map[string]map[string]string{
		"good/good.go": {},
		"a/a.go":       {"A": k, "B": k, "C": k},
		"b/b.go":       {"B": from("m/good", "x.V"), "D": from("m/good", "x.T")},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %v (%v), want %v", got, err, want)
	}
}
