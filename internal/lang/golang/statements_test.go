package golang

import (
	"maps"
	"testing"
)

// Each line of a statement maps to the line it starts on; a switch's case
// line maps to the switch, which evaluates it (#331), and a select's
// comm-clause line to the select, likewise (#1088); braces, labels, the
// case lines of type switches, comments, blank lines and declarations
// outside functions map to nothing (#260).
func TestStatementLines(t *testing.T) {
	src := []byte(`package p

import "fmt"

var v = 3

// F does things.
func F(a int, ch chan int) int {
	x := a +
		1
	// a comment

	if x > 2 {
		return x
	} else if x < 0 {
		panic("neg")
	}
outer:
	for i := 0; i < 3; i++ {
		for range ch {
			break outer
		}
	}
	switch {
	case x > 9:
		x = 9
	}
	var y any = x
	switch y.(type) {
	case int:
		x++
	}
	select {
	case v := <-ch:
		x = v
	case ch <- a +
		1:
	default:
	}
	defer func() {
		fmt.Println(x)
	}()
	{
		x--
	}
	return x
}

// Asm is implemented in assembly: no body.
func Asm()
`)
	want := map[int]int{
		9: 9, 10: 9, // a statement over two lines
		13: 13, 14: 14, 15: 15, 16: 16, // if, else if: headers
		19: 19, 20: 20, 21: 21, // for, range, break; not the label
		24: 24, 25: 24, 26: 26, // switch, its case line
		28: 28, 29: 29, 31: 31, // type switch: not the case line
		33: 33, 34: 33, 35: 35, 36: 33, 37: 33, 38: 33, // select owns its comm-clause lines, single- and multi-line, and default
		40: 40, 41: 41, 42: 40, // defer with a closure: its statement, its last line
		44: 44, 46: 46, // a bare block, return
	}

	got, err := Go{}.StatementLines(src)

	if err != nil || !maps.Equal(got, want) {
		t.Errorf("got %v (err %v), want %v", got, err, want)
	}
	if _, err := (Go{}).StatementLines([]byte("package p\n\nfunc {")); err == nil {
		t.Error("source that does not parse: no error")
	}
}

// Tests maps each top-level Test function to its source text, its doc
// comment included; TestMain, methods and other functions are no tests.
func TestTests(t *testing.T) {
	src := []byte(`package p

import "testing"

func helper() int {
	return 1
}

// TestA checks a.
func TestA(t *testing.T) {
	// inside A
	_ = helper()
}

func TestMain(m *testing.M) {
	m.Run()
}

type s struct{}

func (s) TestMethod() int {
	return 0
}

func TestB(t *testing.T) {
	// inside B
}
`)
	want := map[string]string{
		"TestA": "// TestA checks a.\nfunc TestA(t *testing.T) {\n\t// inside A\n\t_ = helper()\n}",
		"TestB": "func TestB(t *testing.T) {\n\t// inside B\n}",
	}

	got, err := Go{}.Tests(src)

	if err != nil || !maps.Equal(got, want) {
		t.Errorf("got %q (err %v), want %q", got, err, want)
	}
	if _, err := (Go{}).Tests([]byte("package p\n\nfunc {")); err == nil {
		t.Error("source that does not parse: no error")
	}
}

// NonTests prints the package clause and every declaration but the Test
// functions, one per line, then the comments outside the tests.
func TestNonTests(t *testing.T) {
	src := []byte(`//go:build unix

package p

import "testing"

func helper() int {
	return 1
}

// TestA checks a.
func TestA(t *testing.T) {
	// inside A
	_ = helper()
}

func TestMain(m *testing.M) {
	m.Run()
}

type s struct{}

func (s) TestMethod() int {
	return 0
}

func TestB(t *testing.T) {
	// inside B
}

// trailing
`)
	want := `package p
import "testing"
func helper() int {
	return 1
}
func TestMain(m *testing.M) {
	m.Run()
}
type s struct{}
func (s) TestMethod() int {
	return 0
}
//go:build unix
// trailing
`

	got, err := Go{}.NonTests(src)

	if err != nil || got != want {
		t.Errorf("got %q (err %v), want %q", got, err, want)
	}
	if _, err := (Go{}).NonTests([]byte("package p\n\nfunc {")); err == nil {
		t.Error("source that does not parse: no error")
	}
}
