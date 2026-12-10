package main

import (
	"fmt"
	"strings"
	"testing"
)

// nestShape is groups as text, each "kind[start,end]" with its children in
// parentheses, for the nest tests.
func nestShape(groups []*group) string {
	var parts []string
	for _, g := range groups {
		s := fmt.Sprintf("%s[%d,%d]", g.kind, g.start, g.end)
		if len(g.children) > 0 {
			s += "(" + nestShape(g.children) + ")"
		}
		parts = append(parts, s)
	}
	return strings.Join(parts, " ")
}

// nest puts each group under the smallest group whose place holds it, in
// source order; of two groups at the same place, a block holds a clause, a
// clause a statement and a statement an expression, whatever their input
// order (#1251).
func TestNest(t *testing.T) {
	g := func(kind string, start, end int) *group { return &group{kind: kind, start: start, end: end} }
	for _, tc := range []struct {
		name   string
		groups []*group
		want   string
	}{
		{"siblings stay at the top", []*group{g("expr", 0, 2), g("expr", 3, 5)}, "expr[0,2] expr[3,5]"},
		{"source order", []*group{g("expr", 3, 5), g("expr", 0, 2)}, "expr[0,2] expr[3,5]"},
		{"an outer holds the inner ones", []*group{g("expr", 2, 4), g("stmt", 0, 10), g("expr", 5, 7)}, "stmt[0,10](expr[2,4] expr[5,7])"},
		{"of the same start, the longer holds", []*group{g("expr", 0, 4), g("expr", 0, 10)}, "expr[0,10](expr[0,4])"},
		{"deep", []*group{g("expr", 2, 3), g("expr", 1, 9), g("block", 0, 10)}, "block[0,10](expr[1,9](expr[2,3]))"},
		{"a sibling after a nest", []*group{g("expr", 0, 4), g("expr", 1, 2), g("expr", 5, 6)}, "expr[0,4](expr[1,2]) expr[5,6]"},
		{"a statement holds an expression at its place", []*group{g("expr", 0, 5), g("stmt", 0, 5)}, "stmt[0,5](expr[0,5])"},
		{"a block holds a statement at its place", []*group{g("stmt", 0, 5), g("block", 0, 5)}, "block[0,5](stmt[0,5])"},
		{"a block holds a clause at its place", []*group{g("clause", 0, 5), g("block", 0, 5)}, "block[0,5](clause[0,5])"},
		{"a clause holds a statement at its place", []*group{g("stmt", 0, 5), g("clause", 0, 5)}, "clause[0,5](stmt[0,5])"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := nestShape(nest(tc.groups)); got != tc.want {
				t.Errorf("nest = %s, want %s", got, tc.want)
			}
		})
	}
}
