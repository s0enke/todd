package golang

import (
	"strings"
	"testing"
)

// A var whose values call nothing is an addition no old test can feel
// (#985, Q95): literals, composite literals, a typed value, a zero value
// only name data. One whose values call anything may run code at init and
// is none; a conversion counts as a call, as the AST can't tell the two
// apart.
func TestVarAddable(t *testing.T) {
	for src, want := range map[string]bool{
		"var table = []struct{ a, b int }{{1, 2}, {3, 4}}": true,
		`var errX brokenError = "broken"`:                  true,
		`var a, b = 1, "x"`:                                true,
		"var n int":                                        true,
		`var errX = errors.New("x")`:                       false,
		"var n = int64(1)":                                 false,
		`var xs = []int{len("ab")}`:                        false,
		`const n = len("ab")`:                              true, // a const runs nothing: its rule stays
	} {
		decls, err := Go{}.Decls([]byte("package calc\n\n" + src + "\n"))
		found, addable := false, false
		for _, d := range decls {
			if strings.HasPrefix(d.Source, strings.Fields(src)[0]+" ") {
				found, addable = true, d.Addable
			}
		}
		if err != nil || !found || addable != want {
			t.Errorf("%s: found %v, addable %v, error %v; want addable %v", src, found, addable, err, want)
		}
	}
}
