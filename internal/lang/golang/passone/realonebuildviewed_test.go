package main

import (
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// The literal 1 -> 2 in a == 1 || a == 2 compiles in the one build, where
// the closure hides the redundant or from go test's vet (#1276): its view
// puts the 2 in place with the site's go/types type, vet rejects it, and
// the mutant falls back to its own build; the 1 -> 0 mutant stays
// switched.
func TestRealOneBuildViewed(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"go.mod":                        "module example.com/calc\n\ngo 1.25\n",
		"calc/calc.go":                  "package calc\n\nfunc Either(a int) bool { return a == 1 || a == 2 }\n",
		".todd-passone/overlays/1.go":   "package calc\n\nfunc Either(a int) bool { return a == 2 || a == 2 }\n",
		".todd-passone/overlays/1.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/1.go"}}`,
		".todd-passone/overlays/2.go":   "package calc\n\nfunc Either(a int) bool { return a == 0 || a == 2 }\n",
		".todd-passone/overlays/2.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/2.go"}}`,
	})
	t.Chdir(root)

	fell, out, views := oneBuildViewed(root, "calc", []mutant{{N: 1, ID: "a"}, {N: 2, ID: "b"}}, func(overlay, out string) string {
		problem, _ := readLog{}.build("", "calc", overlay, out)
		return problem
	}, func(overlay string) map[string][]int {
		lines := map[string][]int{}
		for file, found := range vetFindings("calc", overlay) {
			for _, f := range found {
				lines[file] = append(lines[file], f.line)
			}
		}
		return lines
	})

	if len(fell) != 1 || fell[1] != "vet finding" || out != "" || views != 2 {
		t.Errorf("got fell %v, output %q, %d views; want mutant 1 as a vet finding, a one build that compiled and two views", fell, out, views)
	}
}
