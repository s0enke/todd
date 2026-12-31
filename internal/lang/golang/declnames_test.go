package golang

import (
	"slices"
	"testing"
)

// A const, var or type declaration carries each name that it declares: its
// keys in the bindings (#2231). A function has its key, and an import and the
// package clause declare no name of the package.
func TestDeclNames(t *testing.T) {
	src := []byte(`package p

import "os"

func f() { os.Exit(0) }

type s struct{}

type (
	a = s
	b[T any] int
)

const c, d = 1, 2

var (
	v    int
	_, w = 1, 2
)
`)

	decls, err := Go{}.Decls(src)
	var got []string
	for _, d := range decls {
		got = append(got, d.Names)
	}

	if want := []string{"", "", "", "s", "a b", "c d", "v _ w"}; err != nil || !slices.Equal(got, want) {
		t.Errorf("got %q (err %v), want %q", got, err, want)
	}
}
