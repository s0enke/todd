package main

import (
	"strings"
	"testing"
)

// A mutant that only changes the comparison an if with an empty body and no
// else tests is equivalent (#1294): either branch does nothing, and the
// operands still run. A body, an else or a changed operand keeps it.
func TestEmptyIfCondition(t *testing.T) {
	for _, tc := range []struct {
		name, code, was, now string
		want                 bool
	}{
		{"negated", "if x != \"\" {\n\t}", "!=", "==", true},
		{"boundary", "if n > 1 {\n\t}", ">", ">=", true},
		{"a body", "if x != \"\" {\n\t\tg()\n\t}", "!=", "==", false},
		{"an else", "if x != \"\" {\n\t} else {\n\t\tg()\n\t}", "!=", "==", false},
		{"an operand", "if h(n+1) != \"\" {\n\t}", "+", "-", false},
		{"a logical operator", "if h(n) != \"\" && x != \"\" {\n\t}", "&&", "||", false},
		{"an init statement", "if n++; n > 1 {\n\t}", "n++", "n--", false},
		{"unchanged", "if x != \"\" {\n\t}", "!=", "!=", false},
		{"unreadable", "if x != \"\" {\n\t}", "package calc", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			orig := "package calc\n\nfunc F(x string, n int) {\n\t" + tc.code + "\n}\n"
			mut := strings.Replace(orig, tc.was, tc.now, 1)

			if got := emptyIfCondition([]byte(orig), []byte(mut)); got != tc.want {
				t.Errorf("emptyIfCondition = %v, want %v", got, tc.want)
			}
		})
	}
}
