package main

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang/golang"
)

// The keys of the bindings are the keys that the adapter gives the same
// declarations: a function's in the shape, any other declaration's name
// (#2231). Each declaration of the source uses the import, so each has
// bindings.
func TestBindingsHaveTheKeysOfTheShape(t *testing.T) {
	src := `package p

import x "m/good"

func Do() int { return x.F() }

type T struct{ t x.T }

func (T) Value() int { return x.F() }

func (*T) Pointer() int { return x.F() }

type One[E any] struct{ t x.T }

func (One[E]) Value() int { return x.F() }

type Two[K comparable, V any] struct{ t x.T }

func (*Two[K, V]) Pointer() int { return x.F() }

func init() { x.F() }

func init() { x.V++ }

type (
	A = x.T
	B x.T
)

const c, d = x.K, x.K

var (
	v = x.V
	_ = x.F()
)
`
	dir := module(t, map[string]string{"go.mod": gomod, "good/good.go": good, "p.go": src})

	found, err := bindings(dir)
	if err != nil {
		t.Fatal(err)
	}
	read, err := os.ReadFile(filepath.Join(dir, "p.go"))
	if err != nil {
		t.Fatal(err)
	}
	shape, err := golang.Go{}.Shape(read)
	if err != nil {
		t.Fatal(err)
	}
	decls, err := golang.Go{}.Decls(read)
	if err != nil {
		t.Fatal(err)
	}
	want := slices.Collect(maps.Keys(shape.Funcs))
	for _, d := range decls {
		want = append(want, strings.Fields(d.Names)...)
	}
	slices.Sort(want)

	if got := slices.Sorted(maps.Keys(found["p.go"])); !slices.Equal(got, want) {
		t.Errorf("the bindings have the keys %q, the adapter gives %q", got, want)
	}
}
