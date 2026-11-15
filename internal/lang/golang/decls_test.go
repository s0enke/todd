package golang

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// Decls splits everything in a _test.go file but its Test functions into
// declarations, each removable if a leftover use of it fails to compile
// (Q90): not a var, init, TestMain, a method or a blank import, nor
// anything with a directive or a // +build line.
func TestDecls(t *testing.T) {
	src := []byte(`//go:build unix

// +build unix

// Package p is p.
package p

import (
	str "strings"
	_ "embed"
)

import "testing"

import (
	//go:generate echo
	"os"
	. "fmt"
)

// helper helps.
func helper() int {
	// one
	return 1
}

func init() {}

func TestMain(m *testing.M) {
	m.Run()
}

// TestA checks a.
func TestA(t *testing.T) {
	// inside A
	_ = helper()
}

const c = 1

type s struct{}

func (s) String() string {
	return str.Repeat("s", c)
}

var v = 3

var w int

func len() int { return 0 }

func ExampleA() {}

func FuzzA(f *testing.F) {}

//go:noinline
func slow() {}

//go:generate echo
type g int// tail

// free
`)
	want := []lang.Decl{
		{Source: "package p", Removable: true, Addable: true},
		{Source: `str "strings"`, Removable: true, Addable: true, Import: "strings"},
		{Source: `_ "embed"`, Import: "embed"},
		{Source: `"testing"`, Removable: true, Addable: true, Import: "testing"},
		{Source: "//go:generate echo\n\t\"os\"", Removable: true, Import: "os"},
		{Source: `. "fmt"`, Removable: true, Import: "fmt"},
		{Source: "// helper helps.\nfunc helper() int {\n\t// one\n\treturn 1\n}", Removable: true, Addable: true},
		{Source: "func init() {}"},
		{Source: "func TestMain(m *testing.M) {\n\tm.Run()\n}"},
		{Source: "const c = 1", Removable: true, Addable: true},
		{Source: "type s struct{}", Removable: true, Addable: true},
		{Source: "func (s) String() string {\n\treturn str.Repeat(\"s\", c)\n}"},
		{Source: "var v = 3"},
		{Source: "var w int"},
		{Source: "func len() int { return 0 }", Removable: true},
		{Source: "func ExampleA() {}", Removable: true},
		{Source: "func FuzzA(f *testing.F) {}", Removable: true},
		{Source: "//go:noinline\nfunc slow() {}"},
		{Source: "//go:generate echo\ntype g int"},
		{Source: "//go:build unix"},
		{Source: "// +build unix"},
		{Source: "// Package p is p.", Removable: true, Addable: true},
		{Source: "// tail", Removable: true, Addable: true},
		{Source: "// free", Removable: true, Addable: true},
	}

	got, err := Go{}.Decls(src)

	if err != nil || !slices.Equal(got, want) {
		t.Errorf("got %+v (err %v), want %+v", got, err, want)
	}
	if _, err := (Go{}).Decls([]byte("package p\n\nfunc {")); err == nil {
		t.Error("source that does not parse: no error")
	}
}
