package main

import (
	"strings"
	"testing"
)

// render switches a group's children inside its original, the default, and
// leaves its mutant's case as the mutant's text: only one mutant is active,
// so a child's switch there would take its default anyway (#1251).
func TestRenderNested(t *testing.T) {
	src := "package c\n\nfunc f(a, b, c, d int) bool { return a > b && c > d }\n"
	outer, inner := strings.Index(src, "a > b && c > d"), strings.Index(src, "a > b")
	child := &group{kind: "expr", start: inner, end: inner + len("a > b"), typ: "bool", sites: []*site{{n: 1, mutated: "a >= b"}}}
	g := &group{kind: "expr", start: outer, end: outer + len("a > b && c > d"), typ: "bool", sites: []*site{{n: 2, mutated: "a > b || c > d"}}, children: []*group{child}}

	got := render([]byte(src), 0, len(src), []*group{g})

	want := "package c\n\nfunc f(a, b, c, d int) bool { return func() bool {\nswitch toddMutant {\ncase 2:\nreturn a > b || c > d\n}\nreturn func() bool {\nswitch toddMutant {\ncase 1:\nreturn a >= b\n}\nreturn a > b\n}() && c > d\n}() }\n"
	if got != want {
		t.Errorf("render =\n%q\nwant\n%q", got, want)
	}
}
