package golang

import (
	"slices"
	"testing"
)

// Each declaration Decls splits a file into carries its kind and the first
// and last line of its source, doc comment included (#1441). The package
// clause and a free comment have no kind; a comment that holds a
// directive is one.
func TestDeclKindsAndLines(t *testing.T) {
	src := []byte(`//go:build unix

// Package p is p.
package p

import (
	"os"
	//go:generate echo
	"fmt"
)

// f is f.
func f() {
	os.Exit(0)
}

const c = 1

var (
	v = 2
)

type s struct{}

//go:generate echo

// free
`)
	type at struct {
		Source string
		Kind   string
		Lines  [2]int
	}
	want := []at{
		{"package p", "", [2]int{4, 4}},
		{`"os"`, "import", [2]int{7, 7}},
		{"//go:generate echo\n\t\"fmt\"", "import", [2]int{8, 9}},
		{"// f is f.\nfunc f() {\n\tos.Exit(0)\n}", "func", [2]int{12, 15}},
		{"const c = 1", "const", [2]int{17, 17}},
		{"var (\n\tv = 2\n)", "var", [2]int{19, 21}},
		{"type s struct{}", "type", [2]int{23, 23}},
		{"//go:build unix", "directive", [2]int{1, 1}},
		{"// Package p is p.", "", [2]int{3, 3}},
		{"//go:generate echo", "directive", [2]int{25, 25}},
		{"// free", "", [2]int{27, 27}},
	}

	decls, err := Go{}.Decls(src)
	var got []at
	for _, d := range decls {
		got = append(got, at{d.Source, d.Kind, d.Lines})
	}

	if err != nil || !slices.Equal(got, want) {
		t.Errorf("got %+v (err %v), want %+v", got, err, want)
	}
}
