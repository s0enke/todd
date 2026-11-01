package golang

import (
	"maps"
	"testing"
)

// Each line of a statement maps to the line it starts on; a switch's case
// line maps to the switch, which evaluates it (#331); braces, labels, the
// case lines of type switches and selects, comments, blank lines and
// declarations outside functions map to nothing (#260).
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
		28: 28, 29: 29, 31: 31, // type switch
		33: 33, 35: 35, // select; not the case line
		38: 38, 39: 39, 40: 38, // defer with a closure: its statement, its last line
		42: 42, 44: 44, // a bare block, return
	}

	got, err := Go{}.StatementLines(src)

	if err != nil || !maps.Equal(got, want) {
		t.Errorf("got %v (err %v), want %v", got, err, want)
	}
	if _, err := (Go{}).StatementLines([]byte("package p\n\nfunc {")); err == nil {
		t.Error("source that does not parse: no error")
	}
}
