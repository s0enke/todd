package golang

import "testing"

// A statement keeps its own source line in a file gofmt would change
// (#99), and a one-line method's body statement is on the method's line:
// a change there is a changed statement, run or not.
func TestStatementLinesUnformattedAndOneLine(t *testing.T) {
	for _, c := range []struct {
		name, src string
		line      int
	}{
		{"unformatted", "package p\n\nfunc f(q int) float64 {\n\tvar x = 2\n\tif q >= 2 {\n\t\tvar total = float64(q / x) + float64(q % 2);\n\t\treturn total;\n\t}\n\treturn 0\n}\n", 6},
		{"one-line method", "package p\n\nimport \"fmt\"\n\ntype M struct{ C int }\n\nfunc (m M) String() string { return fmt.Sprint(m.C) }\n", 7},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := Go{}.StatementLines([]byte(c.src))
			if err != nil || got[c.line] != c.line {
				t.Errorf("line %d maps to %d (%v), want itself", c.line, got[c.line], err)
			}
		})
	}
}
