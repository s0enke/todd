package main

import (
	"strings"
	"testing"
)

// armAt names the mutant whose arm of the switched file holds a line
// (#1272), as vet reports it: the || -> && arm vet's bools check rejects is
// mutant 1's, from its case to its return; the switch around it and the
// original, which the default restores, are no mutant's.
func TestArmAt(t *testing.T) {
	orig := "package calc\n\nfunc Either(a int) bool { return a == 1 || a == 2 }\n"
	src, fbs := switchFileTyped([]byte(orig), []mutantOverlay{{1, []byte(strings.Replace(orig, "||", "&&", 1))}}, nil)
	if len(fbs) != 0 {
		t.Fatalf("fell back %v", fbs)
	}
	line := func(text string) int {
		before, _, ok := strings.Cut(src, text)
		if !ok {
			t.Fatalf("no %q in %s", text, src)
		}
		return strings.Count(before, "\n") + 1
	}
	for _, c := range []struct {
		name string
		line int
		want int
	}{
		{"case", line("case 1:"), 1},
		{"mutated", line("return a == 1 && a == 2"), 1},
		{"switch", line("switch toddMutant"), 0},
		{"after the arm", line("return a == 1 && a == 2") + 1, 0},
		{"original", line("return a == 1 || a == 2"), 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			n, ok := armAt([]byte(src), c.line)
			if n != c.want || ok != (c.want != 0) {
				t.Errorf("line %d: got mutant %d (%v), want %d in\n%s", c.line, n, ok, c.want, src)
			}
		})
	}
}
