package main

import (
	"strings"
	"testing"
)

// A switch of the code itself is no mutant's arm (#1272): only a switch on
// toddMutant is, so its default and its cases, on names or numbers, name
// no mutant.
func TestArmAtOwnSwitch(t *testing.T) {
	orig := "package calc\n\nconst one = 1\n\nfunc Kind(a int) bool {\n\tswitch a {\n\tcase one:\n\t\treturn a > 0\n\tcase 2:\n\t\treturn a == 2\n\tdefault:\n\t\treturn a < 0\n\t}\n}\n"
	src, fbs := switchFileTyped([]byte(orig), []mutantOverlay{{1, []byte(strings.Replace(orig, "a > 0", "a >= 0", 1))}}, nil)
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
	for _, text := range []string{"case one:", "case 2:", "default:", "return a < 0"} {
		t.Run(text, func(t *testing.T) {
			if n, ok := armAt([]byte(src), line(text)); ok {
				t.Errorf("got mutant %d at %q, want none in\n%s", n, text, src)
			}
		})
	}
}
