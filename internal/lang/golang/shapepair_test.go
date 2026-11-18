package golang

import "testing"

// A method on a type with two type parameters is keyed by its type's name,
// as one on T[K] is.
func TestShapeTwoTypeParams(t *testing.T) {
	src := "package calc\n\ntype M[K comparable, V any] map[K]V\n\nfunc (m M[K, V]) Get(k K) V { return m[k] }\n"

	got := shape(t, src).Funcs

	if f, ok := got["M.Get"]; !ok || f.From != 5 || f.To != 5 || len(got) != 1 {
		t.Errorf("funcs %v, want M.Get on line 5", got)
	}
}
